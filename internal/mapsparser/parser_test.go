package mapsparser

import (
	"testing"
)

func TestParseFunction(t *testing.T) {
	tests := []struct {
		url         string
		expectedLat string
		expectedLon string
		expectError bool
	}{
		{
			url:         "https://www.google.com/maps?q=34.67181857536394,33.03551287400821",
			expectedLat: "34.67181857536394",
			expectedLon: "33.03551287400821",
			expectError: false,
		},
		{
			url:         "https://maps.app.goo.gl/F6X1mF216G1kbuWy7",
			expectedLat: "34.7040502",
			expectedLon: "33.0807065",
			expectError: false,
		},
		{
			url:         "https://www.google.com/maps/place/Bubble+Park/@34.6745499,33.0347053,17z/data=!4m6!3m5!1s0x14e732ffa39cb58f:0xb66f6434bbebbbce!8m2!3d34.6716201!4d33.0354835",
			expectedLat: "34.6716201",
			expectedLon: "33.0354835",
			expectError: false,
		},
		{
			url:         "https://example.com/invalid/url",
			expectedLat: "",
			expectedLon: "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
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
