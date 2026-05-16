package main

import (
	"log"

	"github.com/v9lijj/gmaps2waze/internal/bot"
	"github.com/v9lijj/gmaps2waze/internal/config"
	"github.com/v9lijj/gmaps2waze/internal/geocoder"
)

func main() {
	cfg := config.Load()

	var geo bot.Geocoder
	if cfg.GoogleAPIKey == "" {
		log.Println("GOOGLE_API_KEY is not set — place-name resolution disabled")
	} else {
		g, err := geocoder.NewGoogle(
			cfg.GoogleAPIKey,
			geocoder.WithLanguage(cfg.GeocoderLanguage),
			geocoder.WithRegion(cfg.GeocoderRegion),
		)
		if err != nil {
			log.Fatalf("failed to init geocoder: %v", err)
		}
		geo = g
	}

	bot.Run(cfg.TelegramToken, geo, bot.Options{
		AllowedUserIDs: cfg.AllowedUserIDs,
	})
}
