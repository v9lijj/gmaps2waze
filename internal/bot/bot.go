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
		// Извлекаем URL из текста с помощью регулярного выражения
		urlPattern := regexp.MustCompile(`https?://[^\s]+`)
		matches := urlPattern.FindAllString(msg.Text, -1)
		if len(matches) > 0 {
			urls = append(urls, matches...)
		} else {
			// Если URL не найден, попробуем парсить весь текст (на случай, если это координаты)
			urls = append(urls, msg.Text)
		}
	}

	fmt.Println(urls)
	return urls
}

// isPlainCoordinates проверяет, является ли текст просто координатами (не URL)
func isPlainCoordinates(text string) bool {
	text = strings.TrimSpace(text)
	// Если начинается с http - это точно не просто координаты
	if strings.HasPrefix(text, "http") {
		return false
	}

	// Проверяем различные форматы координат:
	// 1. Англо-американский формат с точкой: 34.7476624, 33.1588385
	coordPatternDot := regexp.MustCompile(`^-?\d+\.?\d*\s*,\s*-?\d+\.?\d*$`)
	if coordPatternDot.MatchString(text) {
		return true
	}

	// 2. Европейский формат с запятой и пробелом: 34,7476624, 33,1588385
	// Разделяем по пробелу
	spaceParts := strings.Fields(text)
	if len(spaceParts) == 2 {
		// Проверяем, что обе части похожи на координаты с запятой
		coordPartPattern := regexp.MustCompile(`^-?\d+,\d+,?$`)
		if coordPartPattern.MatchString(spaceParts[0]) && coordPartPattern.MatchString(spaceParts[1]) {
			return true
		}
	}

	// 3. Европейский формат с точкой с запятой: 34,7476624; 33,1588385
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
					// Проверяем, является ли входной текст просто координатами
					if isPlainCoordinates(raw) {
						// Если это просто координаты - отправляем обе ссылки
						gmapsURL := gmaps.BuildURL(lat, lon)
						wazeURL := waze.BuildURL(lat, lon)
						response := fmt.Sprintf("📍 Координаты: %s, %s\n\n"+
							"🗺 Google Maps:\n%s\n\n"+
							"🚗 Waze:\n%s",
							lat, lon, gmapsURL, wazeURL)
						msg := tgbotapi.NewMessage(update.Message.Chat.ID, response)
						bot.Send(msg)
					} else {
						// Если это Google Maps ссылка - конвертируем в Waze
						wazeURL := waze.BuildURL(lat, lon)
						msg := tgbotapi.NewMessage(update.Message.Chat.ID, wazeURL)
						bot.Send(msg)
					}
					found = true
					break
				}
			}
			// Если не удалось извлечь координаты, отправляем инструкцию
			if !found && len(extractURLs(update.Message)) > 0 {
				helpMsg := "❌ Не удалось извлечь координаты из ссылки.\n\n" +
					"📍 Как получить ссылку с координатами:\n" +
					"1. Откройте место в Google Maps\n" +
					"2. Нажмите правой кнопкой на место\n" +
					"3. Выберите \"Что здесь?\"\n" +
					"4. Внизу появятся координаты - скопируйте их\n" +
					"5. Или нажмите \"Поделиться\" и отправьте ссылку с координатами\n\n" +
					"Примеры:\n" +
					"• Ссылка: https://www.google.com/maps/@34.6716,33.0354,15z\n" +
					"• Координаты: 34.6716, 33.0354"
				msg := tgbotapi.NewMessage(update.Message.Chat.ID, helpMsg)
				bot.Send(msg)
			}
		}
	}
}
