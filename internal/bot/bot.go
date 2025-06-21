package bot

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/v9lijj/gmaps2waze/internal/mapsparser"
	"github.com/v9lijj/gmaps2waze/internal/waze"
)

// extractURLs collects URLs from message entities
func extractURLs(msg *tgbotapi.Message) []string {
	var urls []string
	for _, entity := range msg.Entities {
		switch entity.Type {
		case "url":
			urls = append(urls, msg.Text[entity.Offset:entity.Offset+entity.Length])
		case "text_link":
			if entity.URL != "" {
				urls = append(urls, entity.URL)
			}
		}
	}

	if len(urls) == 0 {
		urls = append(urls, msg.Text) // добавляем весь текст, если нет выделенных URL
	}

	fmt.Println(urls)
	return urls
}

// Run starts the Telegram bot loop
func Run(token string) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}
	log.Printf("Authorized as %s", bot.Self.UserName)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 30
	updates := bot.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			log.Println("Shutting down bot")
			return
		case update := <-updates:
			if update.Message == nil {
				continue
			}
			for _, raw := range extractURLs(update.Message) {
				fmt.Println(raw)
				if lat, lon, err := mapsparser.Parse(raw); err == nil {
					// Передаем их в waze.BuildURL напрямую
					wazeURL := waze.BuildURL(lat, lon) // lat и lon - строки
					msg := tgbotapi.NewMessage(update.Message.Chat.ID, wazeURL)
					bot.Send(msg)
					break
				}
			}
		}
	}
}
