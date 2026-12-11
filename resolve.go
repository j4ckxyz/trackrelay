package main

import (
	"context"
	"strings"
	"sync"
	"time"
)

type release struct {
	metadata
	Source source
	Hub    string
	Links  map[string]string
}

func (catalog *catalogs) resolve(ctx context.Context, item source, cards bool) release {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if item.Short {
		shortCtx, stop := context.WithTimeout(ctx, 2*time.Second)
		expanded, ok := catalog.expand(shortCtx, item)
		stop()
		if !ok {
			return release{}
		}
		item = expanded
	}
	result := release{Source: item, Links: map[string]string{item.Provider: item.URL}}
	page, err := catalog.page(ctx, item.hub(), true)
	if err == nil && (page.Type == "album") == item.Album {
		result.metadata = metadata{Title: page.Title, Artist: page.ArtistName, Cover: artwork(page.ThumbnailURL), Year: page.ReleaseDate.Year, Tracks: page.NumTracks, Seconds: page.Duration / 1000}
		if result.Title == "" {
			if title, artist, ok := strings.Cut(page.meta["og:title"], " by "); ok {
				result.Title, result.Artist = title, artist
			}
		}
		if result.Cover == "" {
			result.Cover = artwork(page.meta["og:image"])
		}
		for _, section := range page.sections {
			for _, link := range section.Links {
				candidate, ok := parseSource(link.URL)
				if !link.Show || !ok || candidate.Short || candidate.Album != item.Album || candidate.Provider == item.Provider {
					continue
				}
				result.Links[candidate.Provider] = candidate.URL
				if (item.Provider == youtube || item.Provider == ytmusic) && (candidate.Provider == youtube || candidate.Provider == ytmusic) {
					continue
				}
				result.Hub = page.URL
			}
		}
	}
	if result.Hub != "" && !cards {
		return result
	}
	if result.Title == "" || (item.Provider == youtube && result.Hub == "") {
		original := catalog.original(ctx, item)
		if original.Title == "" {
			return release{}
		}
		if result.Title == "" {
			result.metadata = original
			result.Cover = artwork(result.Cover)
		}
	}
	if strings.TrimSpace(result.Title) == "" {
		return release{}
	}
	if item.Provider == youtube {
		result.Links[ytmusic] = youtubeLink(ytmusic, item.ID)
	}
	catalog.supplement(ctx, &result)
	return result
}

type cacheEntry struct {
	done    chan struct{}
	result  release
	expires time.Time
}

type resolver struct {
	catalog *catalogs
	cards   bool
	mu      sync.Mutex
	entries map[string]*cacheEntry
}

func newResolver(cards bool) *resolver {
	return &resolver{catalog: newCatalogs(), cards: cards, entries: make(map[string]*cacheEntry)}
}

func (store *resolver) lookup(ctx context.Context, item source) release {
	store.mu.Lock()
	now := time.Now()
	if entry := store.entries[item.URL]; entry != nil && (entry.expires.IsZero() || now.Before(entry.expires)) {
		store.mu.Unlock()
		select {
		case <-entry.done:
			return entry.result
		case <-ctx.Done():
			return release{}
		}
	}
	if len(store.entries) >= 512 {
		var oldest string
		for key, entry := range store.entries {
			if !entry.expires.IsZero() && (oldest == "" || entry.expires.Before(store.entries[oldest].expires)) {
				oldest = key
			}
		}
		delete(store.entries, oldest)
	}
	entry := &cacheEntry{done: make(chan struct{})}
	store.entries[item.URL] = entry
	store.mu.Unlock()

	entry.result = store.catalog.resolve(ctx, item, store.cards)
	ttl := 6 * time.Hour
	if entry.result.Hub == "" {
		ttl = 5 * time.Minute
	}
	if entry.result.Source.URL == "" {
		ttl = 30 * time.Second
	}
	store.mu.Lock()
	entry.expires = time.Now().Add(ttl)
	close(entry.done)
	store.mu.Unlock()
	return entry.result
}
