package mapsparser

import (
	"testing"
)

func TestParseFunction(t *testing.T) {
	tests := []struct {
		name        string
		url         string
		expectedLat string
		expectedLon string
		expectError bool
	}{
		{
			name:        "Query parameter format",
			url:         "https://www.google.com/maps?q=34.67181857536394,33.03551287400821",
			expectedLat: "34.67181857536394",
			expectedLon: "33.03551287400821",
			expectError: false,
		},
		{
			name:        "Short URL (goo.gl)",
			url:         "https://maps.app.goo.gl/F6X1mF216G1kbuWy7",
			expectedLat: "34.7040502",
			expectedLon: "33.0807065",
			expectError: false,
		},
		{
			name:        "Place with exact coordinates (!8m2!3d!4d)",
			url:         "https://www.google.com/maps/place/Bubble+Park/@34.6745499,33.0347053,17z/data=!4m6!3m5!1s0x14e732ffa39cb58f:0xb66f6434bbebbbce!8m2!3d34.6716201!4d33.0354835",
			expectedLat: "34.6716201",
			expectedLon: "33.0354835",
			expectError: false,
		},
		{
			name:        "@ coordinates without exact match",
			url:         "https://www.google.com/maps/@55.755826,37.617300,15z",
			expectedLat: "55.755826",
			expectedLon: "37.617300",
			expectError: false,
		},
		{
			name:        "Search API format",
			url:         "https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278",
			expectedLat: "51.5074",
			expectedLon: "-0.1278",
			expectError: false,
		},
		{
			name:        "maps.google.com with q parameter",
			url:         "https://maps.google.com/maps?q=48.8566,2.3522",
			expectedLat: "48.8566",
			expectedLon: "2.3522",
			expectError: false,
		},
		{
			name:        "Negative coordinates",
			url:         "https://www.google.com/maps?q=-33.8688,151.2093",
			expectedLat: "-33.8688",
			expectedLon: "151.2093",
			expectError: false,
		},
		{
			name:        "Plain coordinates (text)",
			url:         "34.6716201, 33.0354835",
			expectedLat: "34.6716201",
			expectedLon: "33.0354835",
			expectError: false,
		},
		{
			name:        "Plain coordinates without spaces",
			url:         "55.755826,37.617300",
			expectedLat: "55.755826",
			expectedLon: "37.617300",
			expectError: false,
		},
		{
			name:        "European format with comma as decimal separator",
			url:         "34,7476624, 33,1588385",
			expectedLat: "34.7476624",
			expectedLon: "33.1588385",
			expectError: false,
		},
		{
			name:        "European format with semicolon separator",
			url:         "34,7476624; 33,1588385",
			expectedLat: "34.7476624",
			expectedLon: "33.1588385",
			expectError: false,
		},
		{
			name:        "Address instead of coordinates",
			url:         "Sea Breeze 2, Alkinoou 14",
			expectedLat: "",
			expectedLon: "",
			expectError: true,
		},
		{
			name:        "Invalid URL",
			url:         "https://example.com/invalid/url",
			expectedLat: "",
			expectedLon: "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lat, lon, err := Parse(tt.url)
			if (err != nil) != tt.expectError {
				t.Errorf("Parse() error = %v, expectError %v", err, tt.expectError)
			}
			if lat != tt.expectedLat {
				t.Errorf("Parse() lat = %v, want %v", lat, tt.expectedLat)
			}
			if lon != tt.expectedLon {
				t.Errorf("Parse() lon = %v, want %v", lon, tt.expectedLon)
			}
		})
	}
}
