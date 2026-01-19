package main

import (
    "github.com/v9lijj/gmaps2waze/internal/bot"
    "github.com/v9lijj/gmaps2waze/internal/config"
)

func main() {
    cfg := config.Load()
    bot.Run(cfg.TelegramToken)
}
