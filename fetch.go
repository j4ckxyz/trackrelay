package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
)

type catalogs struct {
	client     *http.Client
	mu         sync.Mutex
	appleCalls []time.Time
}

func newCatalogs() *catalogs {
	return &catalogs{client: &http.Client{
		Timeout: 4 * time.Second,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) > 3 || request.URL.Scheme != "https" || request.URL.User != nil {
				return http.ErrUseLastResponse
			}
			switch request.URL.Host {
			case "song.link", "album.link":
				return nil
			}
			return http.ErrUseLastResponse
		},
	}}
}

func (catalog *catalogs) request(ctx context.Context, address string, body io.Reader) (*http.Response, error) {
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	request, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "TrackRelay/1.0 (Discord music link preview)")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("Accept-Language", "en-US,en;q=0.9")
	return catalog.client.Do(request)
}

func (catalog *catalogs) expand(ctx context.Context, item source) (source, bool) {
	for hops := 0; item.Short && hops < 3; hops++ {
		response, err := catalog.request(ctx, item.URL, nil)
		if err != nil {
			return source{}, false
		}
		response.Body.Close()
		location, err := response.Location()
		if err != nil || response.StatusCode/100 != 3 {
			return source{}, false
		}
		next, ok := parseSource(location.String())
		if !ok {
			return source{}, false
		}
		item = next
	}
	return item, !item.Short
}

func (catalog *catalogs) allowApple() bool {
	catalog.mu.Lock()
	defer catalog.mu.Unlock()
	now := time.Now()
	for len(catalog.appleCalls) > 0 && now.Sub(catalog.appleCalls[0]) >= time.Minute {
		catalog.appleCalls = catalog.appleCalls[1:]
	}
	if len(catalog.appleCalls) >= 18 {
		return false
	}
	catalog.appleCalls = append(catalog.appleCalls, now)
	return true
}

func (catalog *catalogs) json(ctx context.Context, address string, target any) bool {
	return catalog.requestJSON(ctx, address, nil, target)
}

func (catalog *catalogs) requestJSON(ctx context.Context, address string, payload any, target any) bool {
	if strings.HasPrefix(address, "https://itunes.apple.com/") && !catalog.allowApple() {
		return false
	}
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			return false
		}
		body = bytes.NewReader(encoded)
	}
	response, err := catalog.request(ctx, address, body)
	if err != nil {
		return false
	}
	defer response.Body.Close()
	return response.StatusCode == http.StatusOK && json.NewDecoder(io.LimitReader(response.Body, 512<<10)).Decode(target) == nil
}

type page struct {
	URL  string
	meta map[string]string
	entityData
	sections []section
}

type entityData struct {
	Title, ArtistName, ThumbnailURL, Type string
	Duration, NumTracks                   int
	ReleaseDate                           struct{ Year int }
}

type section struct {
	Links []struct {
		URL  string
		Show bool
	}
}

func (catalog *catalogs) page(ctx context.Context, address string, hub bool) (page, error) {
	response, err := catalog.request(ctx, address, nil)
	if err != nil {
		return page{}, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return page{}, errors.New(response.Status)
	}
	result := page{URL: response.Request.URL.String(), meta: make(map[string]string)}
	tokens := html.NewTokenizer(io.LimitReader(response.Body, 1<<20))
	for {
		switch tokens.Next() {
		case html.ErrorToken:
			return result, nil
		case html.EndTagToken:
			if !hub && tokens.Token().Data == "head" {
				return result, nil
			}
		case html.StartTagToken, html.SelfClosingTagToken:
			tag, _ := tokens.TagName()
			if string(tag) != "meta" && string(tag) != "script" {
				continue
			}
			var key, value, id string
			for {
				name, attr, more := tokens.TagAttr()
				switch string(name) {
				case "property", "name", "itemprop":
					key = string(attr)
				case "content":
					value = string(attr)
				case "id":
					id = string(attr)
				}
				if !more {
					break
				}
			}
			switch key {
			case "og:title", "og:image", "og:description", "genre", "music:duration":
				result.meta[key] = value
			}
			if hub && id == "__NEXT_DATA__" && tokens.Next() == html.TextToken {
				var payload struct {
					Props struct {
						PageProps struct {
							PageData struct {
								EntityData entityData
								Sections   []section
							}
						}
					}
				}
				if json.Unmarshal(tokens.Text(), &payload) == nil {
					data := payload.Props.PageProps.PageData
					result.entityData, result.sections = data.EntityData, data.Sections
				}
				return result, nil
			}
		}
	}
}

func artwork(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.User != nil || len(raw) > 1500 || parsed.Host == "" {
		return ""
	}
	if parsed.Scheme == "http" {
		parsed.Scheme = "https"
	}
	if parsed.Scheme != "https" {
		return ""
	}
	return parsed.String()
}
