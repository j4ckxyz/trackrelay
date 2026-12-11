package main

import (
	"net/url"
	"regexp"
	"strings"
)

const (
	spotify = "Spotify"
	apple   = "Apple Music"
	ytmusic = "YouTube Music"
	youtube = "YouTube"
	deezer  = "Deezer"
	tidal   = "TIDAL"
	cloud   = "SoundCloud"
	amazon  = "Amazon Music"
)

type source struct {
	Provider, URL, ID, Country string
	Album, Short               bool
}

var (
	webLink     = regexp.MustCompile(`(?i)https?://[^\s<>"\x60]+`)
	spotifyPath = regexp.MustCompile(`^/(?:intl-[a-zA-Z-]+/)?(?:embed/)?(track|album)/([a-zA-Z0-9]{22})$`)
	applePath   = regexp.MustCompile(`^/(?:([a-zA-Z]{2})/)?(song|album)/(?:[^/]+/)?(?:id)?([0-9]+)$`)
	deezerPath  = regexp.MustCompile(`^/(?:[a-z]{2}/)?(track|album)/([0-9]+)$`)
	tidalPath   = regexp.MustCompile(`^/(?:browse/)?(?:album/[0-9]+/)?(track|album)/([0-9]+)$`)
	cloudPath   = regexp.MustCompile(`^/[a-zA-Z0-9_-]+/[a-zA-Z0-9_-]+$`)
	amazonPath  = regexp.MustCompile(`^/albums/([A-Z0-9]{10})$`)
	asin        = regexp.MustCompile(`^[A-Z0-9]{10}$`)
	numeric     = regexp.MustCompile(`^[0-9]+$`)
	videoID     = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)
	shortPath   = regexp.MustCompile(`^/(?:[a-zA-Z0-9_-]+/)?[a-zA-Z0-9_-]+$`)
)

func extract(content string) []source {
	seen := make(map[string]bool)
	var sources []source
	for _, raw := range webLink.FindAllString(content, -1) {
		item, ok := parseSource(strings.TrimRight(raw, ".,;:!?)]}*|’\"'"))
		if !ok || seen[item.URL] {
			continue
		}
		seen[item.URL] = true
		sources = append(sources, item)
		if len(sources) == 3 {
			break
		}
	}
	return sources
}

func parseSource(raw string) (source, bool) {
	parsed, err := url.Parse(raw)
	if err != nil || len(raw) > 1024 || parsed.User != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return source{}, false
	}
	host := strings.ToLower(parsed.Host)
	path := strings.TrimSuffix(parsed.Path, "/")
	query := parsed.Query()
	var item source
	switch host {
	case "spotify.link", "spotify.app.link", "deezer.page.link", "link.deezer.com", "on.soundcloud.com", "tidal.link", "music.amazon.link":
		return source{URL: "https://" + host + path, Short: true}, shortPath.MatchString(path)
	case "open.spotify.com":
		parts := spotifyPath.FindStringSubmatch(path)
		if parts == nil {
			return source{}, false
		}
		item.Provider, item.Album, item.ID = spotify, parts[1] == "album", parts[2]
		item.URL = "https://open.spotify.com/" + parts[1] + "/" + item.ID
	case "music.apple.com", "geo.music.apple.com", "itunes.apple.com":
		parts := applePath.FindStringSubmatch(path)
		if parts == nil {
			return source{}, false
		}
		item.Provider, item.Album, item.ID = apple, parts[2] == "album", parts[3]
		item.Country = strings.ToLower(parts[1])
		item.URL = "https://music.apple.com" + strings.TrimSuffix(parsed.EscapedPath(), "/")
		if query.Has("i") {
			if !numeric.MatchString(query.Get("i")) {
				return source{}, false
			}
			item.ID, item.Album = query.Get("i"), false
			item.URL += "?i=" + item.ID
		}
	case "music.youtube.com", "youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be":
		item.Provider = youtube
		if host == "music.youtube.com" {
			item.Provider = ytmusic
		}
		switch {
		case host == "youtu.be":
			item.ID = strings.TrimPrefix(path, "/")
		case path == "/watch":
			item.ID = query.Get("v")
		case strings.HasPrefix(path, "/shorts/"):
			item.ID = strings.TrimPrefix(path, "/shorts/")
		}
		if !videoID.MatchString(item.ID) {
			return source{}, false
		}
		item.URL = youtubeLink(item.Provider, item.ID)
	case "www.deezer.com", "deezer.com", "listen.tidal.com", "tidal.com", "www.tidal.com":
		pattern, base := tidalPath, "https://tidal.com/"
		item.Provider = tidal
		if host == "deezer.com" || host == "www.deezer.com" {
			pattern, base, item.Provider = deezerPath, "https://www.deezer.com/", deezer
		}
		parts := pattern.FindStringSubmatch(path)
		if parts == nil {
			return source{}, false
		}
		item.Album, item.ID = parts[1] == "album", parts[2]
		item.URL = base + parts[1] + "/" + item.ID
	case "soundcloud.com", "www.soundcloud.com", "m.soundcloud.com":
		if !cloudPath.MatchString(path) || strings.HasSuffix(path, "/sets") || strings.HasPrefix(path, "/discover/") {
			return source{}, false
		}
		item.Provider, item.URL = cloud, "https://soundcloud.com"+path
	case "music.amazon.com", "music.amazon.co.uk", "music.amazon.de", "music.amazon.ca", "music.amazon.fr", "music.amazon.co.jp", "music.amazon.in", "music.amazon.com.au", "music.amazon.it", "music.amazon.es":
		parts := amazonPath.FindStringSubmatch(path)
		if parts == nil {
			return source{}, false
		}
		item.Provider, item.Album, item.ID, item.URL = amazon, true, parts[1], "https://"+host+path
		if query.Has("trackAsin") {
			if !asin.MatchString(query.Get("trackAsin")) {
				return source{}, false
			}
			item.Album, item.ID = false, query.Get("trackAsin")
			item.URL += "?trackAsin=" + item.ID
		}
	default:
		return source{}, false
	}
	return item, true
}

func youtubeLink(provider, id string) string {
	if provider == ytmusic {
		return "https://music.youtube.com/watch?v=" + id
	}
	return "https://www.youtube.com/watch?v=" + id
}

func (item source) hub() string {
	base := "https://song.link/"
	if item.Album {
		base = "https://album.link/"
	}
	code := map[string]string{spotify: "s", apple: "i", youtube: "y", ytmusic: "y", deezer: "d", tidal: "t", amazon: "a"}[item.Provider]
	if code == "" {
		return base + item.URL
	}
	return base + code + "/" + item.ID
}
