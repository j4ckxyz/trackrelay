package main

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/bwmarrin/discordgo"
)

var accents = map[string]int{
	spotify: 0x1DB954, apple: 0xFA405C, ytmusic: 0xFF0033, youtube: 0xFF0033,
	deezer: 0xA238FF, tidal: 0x00C8CC, cloud: 0xFF5500, amazon: 0x25D1DA,
}

var serviceOrder = []string{spotify, apple, ytmusic, deezer, tidal, cloud, amazon, youtube}

func shorten(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	units := 0
	for index, char := range text {
		units += utf16.RuneLen(char)
		if units >= limit {
			return text[:index] + "…"
		}
	}
	return text
}

func (result release) searches() map[string]string {
	query := url.QueryEscape(shorten(result.Artist+" "+videoSuffix.ReplaceAllString(result.Title, ""), 120))
	query = strings.ReplaceAll(query, "+", "%20")
	links := map[string]string{
		spotify: "https://open.spotify.com/search/" + query,
		apple:   "https://music.apple.com/us/search?term=" + query,
		ytmusic: "https://music.youtube.com/search?q=" + query,
	}
	for provider := range result.Links {
		delete(links, provider)
	}
	return links
}

func (result release) plain() string {
	if result.Hub != "" {
		return "<" + result.Hub + ">"
	}
	var links []string
	for _, choices := range []map[string]string{result.Links, result.searches()} {
		for _, name := range serviceOrder {
			link := choices[name]
			if name != result.Source.Provider && link != "" && len(strings.Join(links, "\n"))+len(link) < 1997 {
				links = append(links, "<"+link+">")
			}
		}
	}
	return strings.Join(links, "\n")
}

func (result release) footer() string {
	parts := []string{result.Source.Provider}
	if result.Source.Album {
		parts = append(parts, "Album")
		if result.Tracks > 0 {
			parts = append(parts, fmt.Sprintf("%d tracks", result.Tracks))
		}
	} else {
		parts = append(parts, "Track")
		if result.Seconds > 0 {
			parts = append(parts, fmt.Sprintf("%d:%02d", result.Seconds/60, result.Seconds%60))
		}
	}
	if result.Year > 0 {
		parts = append(parts, strconv.Itoa(result.Year))
	}
	return strings.Join(parts, "  •  ")
}

var markdown = strings.NewReplacer(`\`, `\\`, `*`, `\*`, `_`, `\_`, "`", "\\`", "~", `\~`, "|", `\|`, "[", `\[`, "<", `\<`)

func (result release) message(cards bool) *discordgo.MessageSend {
	message := &discordgo.MessageSend{AllowedMentions: &discordgo.MessageAllowedMentions{Parse: []discordgo.AllowedMentionType{}}}
	if !cards {
		message.Content = result.plain()
		message.Flags = discordgo.MessageFlagsSuppressEmbeds
		return message
	}
	embed := &discordgo.MessageEmbed{
		Title: shorten(result.Title, 256), URL: result.Source.URL,
		Color:  accents[result.Source.Provider],
		Footer: &discordgo.MessageEmbedFooter{Text: result.footer()},
	}
	if result.Cover != "" {
		embed.Thumbnail = &discordgo.MessageEmbedThumbnail{URL: result.Cover}
	}
	if result.Artist != "" {
		embed.Description = "**" + markdown.Replace(shorten(result.Artist, 200)) + "**"
	}
	var searches []string
	missing := result.searches()
	for _, name := range serviceOrder {
		if address := missing[name]; address != "" {
			searches = append(searches, "["+name+"]("+address+")")
		}
	}
	if len(searches) > 0 {
		embed.Description = strings.TrimSpace(embed.Description + "\nSearch: " + strings.Join(searches, "  ·  "))
	}
	row := discordgo.ActionsRow{}
	button := func(name, address string) {
		row.Components = append(row.Components, discordgo.Button{Style: discordgo.LinkButton, Label: name, URL: address})
	}
	if result.Hub != "" {
		embed.URL = result.Hub
		button("All platforms", result.Hub)
	}
	for _, name := range serviceOrder {
		if address := result.Links[name]; address != "" && len(row.Components) < 4 {
			button(name, address)
		}
	}
	message.Embeds = []*discordgo.MessageEmbed{embed}
	message.Components = []discordgo.MessageComponent{row}
	return message
}
