package bot

import (
	"context"
	"errors"
	"strings"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestIsPlainCoordinates(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid coordinates with comma and space", "34.7476624, 33.1588385", true},
		{"Valid coordinates without space", "34.7476624,33.1588385", true},
		{"Valid negative coordinates", "-33.8688, 151.2093", true},
		{"Valid coordinates with extra spaces", "  34.7476624  ,  33.1588385  ", true},
		{"European format with comma decimal separator", "34,7476624, 33,1588385", true},
		{"European format with semicolon separator", "34,7476624; 33,1588385", true},
		{"European format negative coordinates", "-33,8688, 151,2093", true},
		{"URL should be false", "https://www.google.com/maps?q=34.67,33.03", false},
		{"Address should be false", "Sea Breeze 2, Alkinoou 14", false},
		{"Single number should be false", "34.7476624", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isPlainCoordinates(tt.input); got != tt.want {
				t.Errorf("isPlainCoordinates(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestExtractURLs(t *testing.T) {
	tests := []struct {
		name string
		msg  *tgbotapi.Message
		want []string
	}{
		{
			name: "plain text URL",
			msg:  &tgbotapi.Message{Text: "Check this link: https://example.com"},
			want: []string{"https://example.com"},
		},
		{
			name: "text_link entity",
			msg: &tgbotapi.Message{
				Text: "Visit here: [Google](https://www.google.com)",
				Entities: []tgbotapi.MessageEntity{
					{Type: "text_link", Offset: 10, Length: 6, URL: "https://www.google.com"},
				},
			},
			want: []string{"https://www.google.com"},
		},
		{
			name: "no URL falls through to raw text",
			msg:  &tgbotapi.Message{Text: "No links here!"},
			want: []string{"No links here!"},
		},
		{
			name: "Cyrillic text with URL and url-entity (regression: UTF-16 offsets)",
			msg: &tgbotapi.Message{
				Text: "координаты здания\nhttps://maps.app.goo.gl/6Z2C56Pj9uevxbvV9?g_st=atm",
				Entities: []tgbotapi.MessageEntity{
					{Type: "url", Offset: 18, Length: 47},
				},
			},
			want: []string{"https://maps.app.goo.gl/6Z2C56Pj9uevxbvV9?g_st=atm"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractURLs(tt.msg)
			if len(got) != len(tt.want) {
				t.Fatalf("got %d URLs, want %d", len(got), len(tt.want))
			}
			for i, w := range tt.want {
				if got[i] != w {
					t.Errorf("[%d] got %q, want %q", i, got[i], w)
				}
			}
		})
	}
}

// fakeGeocoder lets us drive processInput deterministically in tests.
type fakeGeocoder struct {
	lat, lon string
	err      error
	calls    int
	lastQ    string
}

func (f *fakeGeocoder) Resolve(_ context.Context, q string) (string, string, error) {
	f.calls++
	f.lastQ = q
	return f.lat, f.lon, f.err
}

func TestProcessInput_Coordinates(t *testing.T) {
	reply, ok := processInput(context.Background(), nil, "https://www.google.com/maps?q=34.67,33.03")
	if !ok {
		t.Fatal("expected ok")
	}
	if !strings.Contains(reply, "waze.com/ul?ll=34.67,33.03") {
		t.Errorf("reply should contain Waze URL with coords, got %q", reply)
	}
}

func TestProcessInput_PlainCoordinatesBothLinks(t *testing.T) {
	reply, ok := processInput(context.Background(), nil, "34.6716201, 33.0354835")
	if !ok {
		t.Fatal("expected ok")
	}
	if !strings.Contains(reply, "Google Maps") || !strings.Contains(reply, "Waze") {
		t.Errorf("plain coords reply should include both Google Maps and Waze, got %q", reply)
	}
}

func TestProcessInput_GeocodedQuery(t *testing.T) {
	fake := &fakeGeocoder{lat: "34.6716", lon: "33.0354"}
	reply, ok := processInput(context.Background(), fake, "https://www.google.com/maps/place/Bubble+Park")
	if !ok {
		t.Fatal("expected ok")
	}
	if fake.calls != 1 {
		t.Errorf("expected 1 geocoder call, got %d", fake.calls)
	}
	if fake.lastQ != "Bubble Park" {
		t.Errorf("geocoder got query %q, want %q", fake.lastQ, "Bubble Park")
	}
	if !strings.Contains(reply, "🔍 Resolved: Bubble Park") {
		t.Errorf("reply should mention resolved query, got %q", reply)
	}
	if !strings.Contains(reply, "waze.com/ul?ll=34.6716,33.0354") {
		t.Errorf("reply should contain Waze URL, got %q", reply)
	}
}

func TestProcessInput_GeocoderDisabled(t *testing.T) {
	_, ok := processInput(context.Background(), nil, "Some Address Without Coords")
	if ok {
		t.Error("expected ok=false when no geocoder available for query")
	}
}

func TestProcessInput_GeocoderError(t *testing.T) {
	fake := &fakeGeocoder{err: errors.New("no results")}
	_, ok := processInput(context.Background(), fake, "Nonexistent Place 12345")
	if ok {
		t.Error("expected ok=false when geocoder fails")
	}
}

// fakeSender captures messages sent through it.
type fakeSender struct {
	sent []string
}

func (f *fakeSender) Send(c tgbotapi.Chattable) (tgbotapi.Message, error) {
	if m, ok := c.(tgbotapi.MessageConfig); ok {
		f.sent = append(f.sent, m.Text)
	}
	return tgbotapi.Message{}, nil
}

func TestHandleMessage_SendsWazeLinkForCoords(t *testing.T) {
	snd := &fakeSender{}
	msg := &tgbotapi.Message{
		Text: "https://www.google.com/maps?q=34.67,33.03",
		Chat: &tgbotapi.Chat{ID: 1},
	}
	handleMessage(context.Background(), snd, nil, msg)

	if len(snd.sent) != 1 {
		t.Fatalf("expected 1 message sent, got %d", len(snd.sent))
	}
	if !strings.Contains(snd.sent[0], "waze.com/ul?ll=34.67,33.03") {
		t.Errorf("expected Waze link in reply, got %q", snd.sent[0])
	}
}

func TestHandleMessage_HelpMessageWhenAllFail(t *testing.T) {
	snd := &fakeSender{}
	msg := &tgbotapi.Message{
		Text: "Random Address With No Geocoder",
		Chat: &tgbotapi.Chat{ID: 1},
	}
	handleMessage(context.Background(), snd, nil, msg)

	if len(snd.sent) != 1 {
		t.Fatalf("expected 1 message sent, got %d", len(snd.sent))
	}
	if !strings.Contains(snd.sent[0], "Couldn't convert") {
		t.Errorf("expected help message, got %q", snd.sent[0])
	}
	if !strings.Contains(snd.sent[0], "GOOGLE_API_KEY") {
		t.Errorf("help should mention disabled geocoder when nil, got %q", snd.sent[0])
	}
}

func TestHelpMessage_GeocoderEnabled(t *testing.T) {
	msg := helpMessage(false)
	if strings.Contains(msg, "GOOGLE_API_KEY") {
		t.Errorf("help should not mention GOOGLE_API_KEY when geocoder is enabled, got %q", msg)
	}
}

func TestIsAllowed(t *testing.T) {
	tests := []struct {
		name  string
		msg   *tgbotapi.Message
		allow map[int64]struct{}
		want  bool
	}{
		{
			name:  "empty allow-list permits everyone",
			msg:   &tgbotapi.Message{From: &tgbotapi.User{ID: 999}},
			allow: nil,
			want:  true,
		},
		{
			name:  "user in allow-list is permitted",
			msg:   &tgbotapi.Message{From: &tgbotapi.User{ID: 41928771}},
			allow: map[int64]struct{}{41928771: {}},
			want:  true,
		},
		{
			name:  "user not in allow-list is denied",
			msg:   &tgbotapi.Message{From: &tgbotapi.User{ID: 999}},
			allow: map[int64]struct{}{41928771: {}},
			want:  false,
		},
		{
			name:  "anonymous sender denied when allow-list set",
			msg:   &tgbotapi.Message{From: nil},
			allow: map[int64]struct{}{41928771: {}},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isAllowed(tt.msg, tt.allow); got != tt.want {
				t.Errorf("isAllowed = %v, want %v", got, tt.want)
			}
		})
	}
}
