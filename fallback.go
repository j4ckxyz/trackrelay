package main

import (
	"context"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type metadata struct {
	Title, Artist, Cover  string
	Seconds, Year, Tracks int
}

type match struct {
	metadata
	provider, address string
}

var videoSuffix = regexp.MustCompile(`(?i)\s*[\[(](?:official )?(?:music video|video|audio|lyric video|lyrics|visualizer)[\])]\s*$`)

func splitVideo(title, artist string) metadata {
	if before, after, found := strings.Cut(title, " - "); found {
		artist, title = before, after
	}
	return metadata{Title: videoSuffix.ReplaceAllString(title, ""), Artist: strings.TrimSuffix(artist, " - Topic")}
}

func (catalog *catalogs) original(ctx context.Context, item source) metadata {
	switch item.Provider {
	case apple:
		return catalog.appleLookup(ctx, item, metadata{}).metadata
	case deezer:
		return catalog.deezerLookup(ctx, item, metadata{}).metadata
	case ytmusic, cloud:
		endpoint := "https://www.youtube.com/oembed?format=json&url=" + url.QueryEscape(youtubeLink(youtube, item.ID))
		if item.Provider == cloud {
			endpoint = "https://soundcloud.com/oembed?format=json&url=" + url.QueryEscape(item.URL)
		}
		var data struct {
			Title  string
			Artist string `json:"author_name"`
			Cover  string `json:"thumbnail_url"`
		}
		if !catalog.json(ctx, endpoint, &data) {
			return metadata{}
		}
		info := splitVideo(strings.TrimSuffix(data.Title, " by "+data.Artist), data.Artist)
		info.Cover = data.Cover
		return info
	}
	page, err := catalog.page(ctx, item.URL, false)
	if err != nil {
		return metadata{}
	}
	title, description := page.meta["og:title"], page.meta["og:description"]
	var info metadata
	switch item.Provider {
	case youtube:
		if page.meta["genre"] != "Music" {
			return metadata{}
		}
		info = splitVideo(title, "")
	case spotify:
		info.Title = title
		info.Artist, _, _ = strings.Cut(description, " · ")
	case tidal:
		info = splitVideo(title, "")
	case amazon:
		info.Title, info.Artist, _ = strings.Cut(title, " by ")
	}
	info.Seconds, _ = strconv.Atoi(page.meta["music:duration"])
	info.Cover = page.meta["og:image"]
	return info
}

func normalize(text string) string {
	return strings.Map(func(char rune) rune {
		if unicode.IsLetter(char) || unicode.IsNumber(char) {
			return unicode.ToLower(char)
		}
		return -1
	}, text)
}

func (info metadata) matches(other metadata) bool {
	if normalize(info.Title) == "" || normalize(info.Artist) == "" || normalize(info.Title) != normalize(other.Title) || normalize(info.Artist) != normalize(other.Artist) {
		return false
	}
	difference := info.Seconds - other.Seconds
	return info.Seconds == 0 || other.Seconds == 0 || (difference >= -5 && difference <= 5)
}

func (catalog *catalogs) appleLookup(ctx context.Context, item source, info metadata) match {
	address := "https://itunes.apple.com/lookup?id=" + item.ID
	if item.Country != "" {
		address += "&country=" + item.Country
	}
	search := item.Provider != apple
	if search {
		entity := "song"
		if item.Album {
			entity = "album"
		}
		address = "https://itunes.apple.com/search?term=" + url.QueryEscape(info.Artist+" "+info.Title) + "&entity=" + entity + "&limit=8"
	}
	var data struct {
		Results []struct {
			TrackName, CollectionName, ArtistName, ArtworkURL100, TrackViewURL, CollectionViewURL, ReleaseDate string
			TrackTimeMillis, TrackCount                                                                        int
		}
	}
	if !catalog.json(ctx, address, &data) {
		return match{}
	}
	for _, record := range data.Results {
		result := metadata{Artist: record.ArtistName, Title: record.TrackName, Seconds: record.TrackTimeMillis / 1000,
			Cover: strings.Replace(record.ArtworkURL100, "/100x100bb.", "/600x600bb.", 1)}
		date, _ := time.Parse(time.RFC3339, record.ReleaseDate)
		if !date.IsZero() {
			result.Year = date.Year()
		}
		link := record.TrackViewURL
		if item.Album {
			result.Title, result.Tracks, link = record.CollectionName, record.TrackCount, record.CollectionViewURL
		}
		candidate, ok := parseSource(link)
		if ok && candidate.Provider == apple && candidate.Album == item.Album && ((!search && candidate.ID == item.ID) || (search && info.matches(result))) {
			return match{result, apple, candidate.URL}
		}
	}
	return match{}
}

type deezerRecord struct {
	ID       int64
	Title    string
	Duration int
	Artist   struct{ Name string }
	Album    struct {
		Cover string `json:"cover_big"`
	}
	AlbumCover string `json:"cover_big"`
	Tracks     int    `json:"nb_tracks"`
}

func (catalog *catalogs) deezerLookup(ctx context.Context, item source, info metadata) match {
	kind := "track"
	if item.Album {
		kind = "album"
	}
	var data struct{ Data []deezerRecord }
	if item.Provider == deezer {
		var record deezerRecord
		if !catalog.json(ctx, "https://api.deezer.com/"+kind+"/"+item.ID, &record) || strconv.FormatInt(record.ID, 10) != item.ID {
			return match{}
		}
		data.Data = []deezerRecord{record}
	} else {
		address := "https://api.deezer.com/search/" + kind + "?q=" + url.QueryEscape(info.Artist+" "+info.Title) + "&limit=8"
		if !catalog.json(ctx, address, &data) {
			return match{}
		}
	}
	for _, record := range data.Data {
		result := metadata{Artist: record.Artist.Name, Title: record.Title, Seconds: record.Duration, Cover: record.Album.Cover}
		if item.Album {
			result.Cover, result.Tracks, result.Seconds = record.AlbumCover, record.Tracks, 0
		}
		if record.ID > 0 && (item.Provider == deezer || info.matches(result)) {
			return match{result, deezer, "https://www.deezer.com/" + kind + "/" + strconv.FormatInt(record.ID, 10)}
		}
	}
	return match{}
}

func (catalog *catalogs) spotifyLookup(ctx context.Context, info metadata) match {
	payload := []map[string]string{{"artist_name": info.Artist, "track_name": info.Title, "release_name": ""}}
	var data []struct {
		IDs []string `json:"spotify_track_ids"`
	}
	if !catalog.requestJSON(ctx, "https://labs.api.listenbrainz.org/spotify-id-from-metadata/json", payload, &data) || len(data) == 0 || len(data[0].IDs) == 0 {
		return match{}
	}
	item, ok := parseSource("https://open.spotify.com/track/" + data[0].IDs[0])
	if !ok {
		return match{}
	}
	candidate := catalog.original(ctx, item)
	if !info.matches(candidate) {
		return match{}
	}
	return match{candidate, spotify, item.URL}
}

func (catalog *catalogs) supplement(ctx context.Context, result *release) {
	if result.Title == "" || result.Artist == "" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 1800*time.Millisecond)
	defer cancel()
	replies := make(chan match, 3)
	item, info := result.Source, result.metadata
	if item.Provider == ytmusic || item.Provider == youtube {
		info = splitVideo(info.Title, info.Artist)
	}
	pending := 0
	if !item.Album && result.Links[spotify] == "" {
		pending++
		go func() { replies <- catalog.spotifyLookup(ctx, info) }()
	}
	if result.Links[apple] == "" {
		pending++
		go func() { replies <- catalog.appleLookup(ctx, item, info) }()
	}
	if result.Hub == "" && result.Links[deezer] == "" {
		pending++
		go func() { replies <- catalog.deezerLookup(ctx, item, info) }()
	}
	for ; pending > 0; pending-- {
		candidate := <-replies
		if candidate.address == "" {
			continue
		}
		result.Links[candidate.provider] = candidate.address
		cover := artwork(candidate.Cover)
		if cover != "" && (result.Cover == "" || (candidate.provider == apple && (item.Provider == youtube || item.Provider == ytmusic))) {
			result.Cover = cover
		}
		if result.Seconds == 0 {
			result.Seconds = candidate.Seconds
		}
	}
}
