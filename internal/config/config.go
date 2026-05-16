package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds application configuration.
type Config struct {
	TelegramToken    string
	GoogleAPIKey     string
	GeocoderLanguage string
	GeocoderRegion   string
	// AllowedUserIDs is the set of Telegram user IDs allowed to interact
	// with the bot. An empty map means "no restriction".
	AllowedUserIDs map[int64]struct{}
}

// Load reads environment variables into Config.
// TELEGRAM_BOT_TOKEN is mandatory; the rest are optional.
func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println(".env not found, reading ENV variables")
	}

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN must be set")
	}

	return &Config{
		TelegramToken:    token,
		GoogleAPIKey:     os.Getenv("GOOGLE_API_KEY"),
		GeocoderLanguage: os.Getenv("GEOCODER_LANGUAGE"),
		GeocoderRegion:   os.Getenv("GEOCODER_REGION"),
		AllowedUserIDs:   parseUserIDs(os.Getenv("ALLOWED_USER_IDS")),
	}
}

// parseUserIDs turns a comma-separated string of integers into a set.
// Whitespace around values is tolerated. Invalid entries are logged and skipped
// rather than fatal — keeps the bot running even if one ID is malformed.
func parseUserIDs(raw string) map[int64]struct{} {
	out := make(map[int64]struct{})
	if strings.TrimSpace(raw) == "" {
		return out
	}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			log.Printf("ALLOWED_USER_IDS: skipping invalid entry %q: %v", part, err)
			continue
		}
		out[id] = struct{}{}
	}
	return out
}
