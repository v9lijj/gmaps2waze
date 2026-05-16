// Package bot runs the Telegram bot loop and orchestrates URL parsing,
// optional geocoding, and Waze link generation.
package bot

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"regexp"
	"strings"
	"syscall"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/v9lijj/gmaps2waze/internal/gmaps"
	"github.com/v9lijj/gmaps2waze/internal/mapsparser"
	"github.com/v9lijj/gmaps2waze/internal/waze"
)

// Geocoder resolves a place name or address to coordinates.
// Defined here (where it is used) per the "small interfaces" Go idiom.
type Geocoder interface {
	Resolve(ctx context.Context, query string) (lat, lon string, err error)
}

const handleTimeout = 20 * time.Second

var urlPattern = regexp.MustCompile(`https?://[^\s]+`)

// trailingPunct are characters often glued onto the end of a URL by markdown
// or natural prose (closing paren, dot, comma…). They are never the last
// meaningful character of a URL we care about, so we strip them.
const trailingPunct = `).,;!?]"'`

func trimTrailingPunct(s string) string {
	return strings.TrimRight(s, trailingPunct)
}

// extractURLs collects URLs from a Telegram message.
//
// For "url" type entities (raw URLs auto-detected by Telegram) we re-extract
// via regex from msg.Text because entity.Offset/Length are in UTF-16 code units
// while Go strings are byte-indexed — slicing directly corrupts the URL when
// the message contains non-ASCII characters (e.g. Cyrillic) before the URL.
//
// For "text_link" entities (markdown-style links) entity.URL already holds the
// target, so no slicing is required.
//
// Falls back to the raw text when neither yields a URL — handy for plain-coord
// inputs like "34.7, 33.1".
func extractURLs(msg *tgbotapi.Message) []string {
	var urls []string
	seen := make(map[string]bool)
	add := func(u string) {
		if u == "" || seen[u] {
			return
		}
		seen[u] = true
		urls = append(urls, u)
	}

	for _, entity := range msg.Entities {
		if entity.Type == "text_link" {
			add(entity.URL)
		}
	}

	for _, hit := range urlPattern.FindAllString(msg.Text, -1) {
		add(trimTrailingPunct(hit))
	}

	if len(urls) == 0 {
		urls = append(urls, msg.Text)
	}

	return urls
}

// isPlainCoordinates reports whether the text is a bare "lat,lon" pair
// rather than a URL or place name.
func isPlainCoordinates(text string) bool {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "http") {
		return false
	}

	coordPatternDot := regexp.MustCompile(`^-?\d+\.?\d*\s*,\s*-?\d+\.?\d*$`)
	if coordPatternDot.MatchString(text) {
		return true
	}

	if spaceParts := strings.Fields(text); len(spaceParts) == 2 {
		coordPartPattern := regexp.MustCompile(`^-?\d+,\d+,?$`)
		if coordPartPattern.MatchString(spaceParts[0]) && coordPartPattern.MatchString(spaceParts[1]) {
			return true
		}
	}

	if strings.Contains(text, ";") {
		semiParts := strings.Split(text, ";")
		if len(semiParts) == 2 {
			coordPartPattern := regexp.MustCompile(`^-?\d+,\d+$`)
			if coordPartPattern.MatchString(strings.TrimSpace(semiParts[0])) &&
				coordPartPattern.MatchString(strings.TrimSpace(semiParts[1])) {
				return true
			}
		}
	}

	return false
}

// Sender is the minimal subset of the Telegram bot API used here.
type Sender interface {
	Send(c tgbotapi.Chattable) (tgbotapi.Message, error)
}

// Options configure Run.
type Options struct {
	// AllowedUserIDs restricts which Telegram users can interact with the bot.
	// An empty/nil map disables the check (open mode).
	AllowedUserIDs map[int64]struct{}
}

// Run starts the Telegram bot loop. If geocoder is nil, place-name resolution
// is disabled and only coordinate-bearing inputs are handled.
func Run(token string, geocoder Geocoder, opts Options) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}
	log.Printf("Authorized as %s", bot.Self.UserName)

	if len(opts.AllowedUserIDs) == 0 {
		log.Println("⚠️  ALLOWED_USER_IDS is empty — bot accepts requests from anyone")
	} else {
		log.Printf("ALLOWED_USER_IDS active: %d user(s)", len(opts.AllowedUserIDs))
	}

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
			if !isAllowed(update.Message, opts.AllowedUserIDs) {
				logDenied(update.Message)
				continue
			}
			handleMessage(ctx, bot, geocoder, update.Message)
		}
	}
}

// isAllowed reports whether the sender is permitted to use the bot.
// An empty allow-list means everyone is permitted.
func isAllowed(msg *tgbotapi.Message, allow map[int64]struct{}) bool {
	if len(allow) == 0 {
		return true
	}
	if msg.From == nil {
		return false
	}
	_, ok := allow[msg.From.ID]
	return ok
}

func logDenied(msg *tgbotapi.Message) {
	if msg.From == nil {
		log.Printf("denied: anonymous sender, chat=%d", msg.Chat.ID)
		return
	}
	log.Printf("denied: user_id=%d username=%q chat=%d",
		msg.From.ID, msg.From.UserName, msg.Chat.ID)
}

func handleMessage(ctx context.Context, sender Sender, geocoder Geocoder, msg *tgbotapi.Message) {
	reqCtx, cancel := context.WithTimeout(ctx, handleTimeout)
	defer cancel()

	inputs := extractURLs(msg)
	for _, raw := range inputs {
		reply, ok := processInput(reqCtx, geocoder, raw)
		if !ok {
			continue
		}
		send(sender, msg.Chat.ID, reply)
		return
	}

	if len(inputs) > 0 {
		send(sender, msg.Chat.ID, helpMessage(geocoder == nil))
	}
}

// processInput parses a single input string and returns the reply text to send.
// Returns ok=false if the input couldn't be turned into a Waze link.
func processInput(ctx context.Context, geocoder Geocoder, raw string) (string, bool) {
	res, err := mapsparser.Parse(ctx, raw)
	if err != nil {
		log.Printf("parse failed for %q: %v", raw, err)
		return "", false
	}

	if res.Lat != "" && res.Lon != "" {
		if isPlainCoordinates(raw) {
			return formatCoordinatesReply(res.Lat, res.Lon), true
		}
		return waze.BuildURL(res.Lat, res.Lon), true
	}

	if res.Query == "" {
		return "", false
	}

	if geocoder == nil {
		log.Printf("query %q requires geocoding but no geocoder configured", res.Query)
		return "", false
	}

	lat, lon, err := geocoder.Resolve(ctx, res.Query)
	if err != nil {
		log.Printf("geocoding failed for %q: %v", res.Query, err)
		return "", false
	}
	return formatResolvedReply(res.Query, lat, lon), true
}

func formatCoordinatesReply(lat, lon string) string {
	return fmt.Sprintf("📍 Coordinates: %s, %s\n\n"+
		"🗺 Google Maps:\n%s\n\n"+
		"🚗 Waze:\n%s",
		lat, lon,
		gmaps.BuildURL(lat, lon),
		waze.BuildURL(lat, lon),
	)
}

func formatResolvedReply(query, lat, lon string) string {
	return fmt.Sprintf("🔍 Resolved: %s\n\n🚗 Waze:\n%s",
		query, waze.BuildURL(lat, lon),
	)
}

func helpMessage(geocoderDisabled bool) string {
	base := "❌ Couldn't convert this link to Waze.\n\n" +
		"📍 How to share a location:\n" +
		"1. Open the place in Google Maps\n" +
		"2. Tap \"Share\" and paste the link here\n" +
		"3. Or right-click on a map point and copy the coordinates\n\n" +
		"Examples:\n" +
		"• https://maps.app.goo.gl/...\n" +
		"• https://www.google.com/maps/place/Bubble+Park\n" +
		"• 34.6716, 33.0354"
	if geocoderDisabled {
		base += "\n\n⚠️ Place-name resolution is disabled (GOOGLE_API_KEY not set)."
	}
	return base
}

func send(sender Sender, chatID int64, text string) {
	if _, err := sender.Send(tgbotapi.NewMessage(chatID, text)); err != nil {
		log.Printf("send failed: %v", err)
	}
}

// staticAssert that *tgbotapi.BotAPI implements Sender.
var _ Sender = (*tgbotapi.BotAPI)(nil)
