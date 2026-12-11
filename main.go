package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

func main() {
	preview := flag.String("preview", "", "print the Discord payload for a music URL without logging in")
	flag.Parse()
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatal("Cannot parse .env; check its format.")
	}
	cards := true
	if value := os.Getenv("CARD_MODE"); value != "" {
		var err error
		cards, err = strconv.ParseBool(value)
		if err != nil {
			log.Fatal("Set CARD_MODE to true or false.")
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	store := newResolver(cards)
	if *preview != "" {
		items := extract(*preview)
		if len(items) != 1 {
			log.Fatal("Provide one supported track or album URL.")
		}
		result := store.lookup(ctx, items[0])
		if result.Source.URL == "" {
			log.Fatal("No music match. Check the URL or try again later.")
		}
		encoder := json.NewEncoder(os.Stdout)
		encoder.SetIndent("", "  ")
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(result.message(cards)); err != nil {
			log.Fatal(err)
		}
		return
	}
	token := strings.TrimSpace(os.Getenv("DISCORD_TOKEN"))
	if token == "" {
		log.Fatal("Set DISCORD_TOKEN in .env, or use -preview with a music URL.")
	}
	if err := serve(ctx, store, token); err != nil {
		log.Fatal(err)
	}
}

type job struct {
	item      source
	reference *discordgo.MessageReference
}

func serve(ctx context.Context, store *resolver, token string) error {
	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return errors.New("could not initialize Discord")
	}
	session.Identify.Intents = discordgo.IntentsGuildMessages | discordgo.IntentsDirectMessages | discordgo.IntentsMessageContent
	session.StateEnabled = false
	jobs := make(chan job, 32)
	session.AddHandler(func(_ *discordgo.Session, ready *discordgo.Ready) {
		log.Printf("Ready as %s (card mode: %t)", ready.User.Username, store.cards)
	})
	session.AddHandler(func(_ *discordgo.Session, event *discordgo.MessageCreate) {
		if event.Author == nil || event.Author.Bot || event.WebhookID != "" || (event.Type != discordgo.MessageTypeDefault && event.Type != discordgo.MessageTypeReply) {
			return
		}
		for _, item := range extract(event.Content) {
			select {
			case jobs <- job{item, event.Reference()}:
			default:
				log.Print("Music queue full; skipping link.")
			}
		}
	})
	for range 4 {
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case task := <-jobs:
					result := store.lookup(ctx, task.item)
					if result.Source.URL == "" {
						continue
					}
					message := result.message(store.cards)
					message.Reference = task.reference
					sendCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
					_, err := session.ChannelMessageSendComplex(task.reference.ChannelID, message, discordgo.WithContext(sendCtx))
					cancel()
					if err != nil {
						log.Printf("Discord reply failed: %v", err)
					}
				}
			}
		}()
	}
	if err := session.Open(); err != nil {
		return fmt.Errorf("Discord connection failed (check token, network and Message Content Intent): %w", err)
	}
	defer session.Close()
	<-ctx.Done()
	return nil
}
