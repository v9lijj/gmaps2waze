package bot

import (
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestIsPlainCoordinates(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "Valid coordinates with comma and space",
			input: "34.7476624, 33.1588385",
			want:  true,
		},
		{
			name:  "Valid coordinates without space",
			input: "34.7476624,33.1588385",
			want:  true,
		},
		{
			name:  "Valid negative coordinates",
			input: "-33.8688, 151.2093",
			want:  true,
		},
		{
			name:  "Valid coordinates with extra spaces",
			input: "  34.7476624  ,  33.1588385  ",
			want:  true,
		},
		{
			name:  "European format with comma decimal separator",
			input: "34,7476624, 33,1588385",
			want:  true,
		},
		{
			name:  "European format with semicolon separator",
			input: "34,7476624; 33,1588385",
			want:  true,
		},
		{
			name:  "European format negative coordinates",
			input: "-33,8688, 151,2093",
			want:  true,
		},
		{
			name:  "URL should be false",
			input: "https://www.google.com/maps?q=34.67,33.03",
			want:  false,
		},
		{
			name:  "Address should be false",
			input: "Sea Breeze 2, Alkinoou 14",
			want:  false,
		},
		{
			name:  "Single number should be false",
			input: "34.7476624",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isPlainCoordinates(tt.input)
			if got != tt.want {
				t.Errorf("isPlainCoordinates(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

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
