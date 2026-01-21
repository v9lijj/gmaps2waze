package bot

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"regexp"
	"strings"
	"syscall"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/v9lijj/gmaps2waze/internal/gmaps"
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
		// Extract URL from text using regex
		urlPattern := regexp.MustCompile(`https?://[^\s]+`)
		matches := urlPattern.FindAllString(msg.Text, -1)
		if len(matches) > 0 {
			urls = append(urls, matches...)
		} else {
			// If no URL found, try parsing entire text (in case it's coordinates)
			urls = append(urls, msg.Text)
		}
	}

	fmt.Println(urls)
	return urls
}

// isPlainCoordinates checks if the text is plain coordinates (not a URL)
func isPlainCoordinates(text string) bool {
	text = strings.TrimSpace(text)
	// If starts with http - definitely not plain coordinates
	if strings.HasPrefix(text, "http") {
		return false
	}

	// Check various coordinate formats:
	// 1. Anglo-American format with dot: 34.7476624, 33.1588385
	coordPatternDot := regexp.MustCompile(`^-?\d+\.?\d*\s*,\s*-?\d+\.?\d*$`)
	if coordPatternDot.MatchString(text) {
		return true
	}

	// 2. European format with comma and space: 34,7476624, 33,1588385
	// Split by space
	spaceParts := strings.Fields(text)
	if len(spaceParts) == 2 {
		// Check that both parts look like coordinates with comma
		coordPartPattern := regexp.MustCompile(`^-?\d+,\d+,?$`)
		if coordPartPattern.MatchString(spaceParts[0]) && coordPartPattern.MatchString(spaceParts[1]) {
			return true
		}
	}

	// 3. European format with semicolon: 34,7476624; 33,1588385
	if strings.Contains(text, ";") {
		semiParts := strings.Split(text, ";")
		if len(semiParts) == 2 {
			coordPartPattern := regexp.MustCompile(`^-?\d+,\d+$`)
			part1 := strings.TrimSpace(semiParts[0])
			part2 := strings.TrimSpace(semiParts[1])
			if coordPartPattern.MatchString(part1) && coordPartPattern.MatchString(part2) {
				return true
			}
		}
	}

	return false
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
			found := false
			for _, raw := range extractURLs(update.Message) {
				fmt.Println(raw)
				if lat, lon, err := mapsparser.Parse(raw); err == nil {
					// Check if input text is plain coordinates
					if isPlainCoordinates(raw) {
						// If plain coordinates - send both links
						gmapsURL := gmaps.BuildURL(lat, lon)
						wazeURL := waze.BuildURL(lat, lon)
						response := fmt.Sprintf("📍 Coordinates: %s, %s\n\n"+
							"🗺 Google Maps:\n%s\n\n"+
							"🚗 Waze:\n%s",
							lat, lon, gmapsURL, wazeURL)
						msg := tgbotapi.NewMessage(update.Message.Chat.ID, response)
						if _, err := bot.Send(msg); err != nil {
							log.Printf("Failed to send message: %v", err)
						}
					} else {
						// If Google Maps link - convert to Waze
						wazeURL := waze.BuildURL(lat, lon)
						msg := tgbotapi.NewMessage(update.Message.Chat.ID, wazeURL)
						if _, err := bot.Send(msg); err != nil {
							log.Printf("Failed to send message: %v", err)
						}
					}
					found = true
					break
				}
			}
			// If couldn't extract coordinates, send instructions
			if !found && len(extractURLs(update.Message)) > 0 {
				helpMsg := "❌ Couldn't extract coordinates from the link.\n\n" +
					"📍 How to get a link with coordinates:\n" +
					"1. Open the location in Google Maps\n" +
					"2. Right-click on the location\n" +
					"3. Select \"What's here?\"\n" +
					"4. Coordinates will appear at the bottom - copy them\n" +
					"5. Or click \"Share\" and send a link with coordinates\n\n" +
					"Examples:\n" +
					"• Link: https://www.google.com/maps/@34.6716,33.0354,15z\n" +
					"• Coordinates: 34.6716, 33.0354"
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, helpMsg)
				if _, err := bot.Send(msg); err != nil {
					log.Printf("Failed to send message: %v", err)
				}
			}
		}
	}
}
