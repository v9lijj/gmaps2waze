package config

import (
    "log"
    "os"

    "github.com/joho/godotenv"
)

// Config holds application configuration
type Config struct {
    TelegramToken string
}

// Load reads environment variables into Config
func Load() *Config {
    if err := godotenv.Load(); err != nil {
        log.Println(".env not found, reading ENV variables")
    }

    token := os.Getenv("TELEGRAM_BOT_TOKEN")
    if token == "" {
        log.Fatal("TELEGRAM_BOT_TOKEN must be set")
    }

    return &Config{TelegramToken: token}
}
