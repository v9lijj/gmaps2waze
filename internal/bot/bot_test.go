package bot

import (
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestExtractURLs(t *testing.T) {
	tests := []struct {
		msg      *tgbotapi.Message
		expected []string
	}{
		{
			msg: &tgbotapi.Message{
				Text: "Check this link: https://example.com",
				Entities: nil,
			},
			expected: []string{"https://example.com"},
		},
		{
			msg: &tgbotapi.Message{
				Text: "Visit here: [Google](https://www.google.com)",
				Entities: []tgbotapi.MessageEntity{
					{
						Type:   "text_link",
						Offset: 10,
						Length: 6,
						URL:    "https://www.google.com",
					},
				},
			},
			expected: []string{"https://www.google.com"},
		},
		{
			msg: &tgbotapi.Message{
				Text: "No links here!",
				Entities: nil,
			},
			expected: []string{"No links here!"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.msg.Text, func(t *testing.T) {
			result := extractURLs(tt.msg)
			if len(result) != len(tt.expected) {
				t.Errorf("Expected %d URLs, got %d", len(tt.expected), len(result))
			}
			for i, expectedURL := range tt.expected {
				if result[i] != expectedURL {
					t.Errorf("Expected URL %s, got %s", expectedURL, result[i])
				}
			}
		})
	}
}
