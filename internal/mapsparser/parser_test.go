package mapsparser

import (
	"context"
	"errors"
	"testing"
)

func TestParse_Coordinates(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantLat string
		wantLon string
	}{
		{
			name:    "Query parameter format",
			input:   "https://www.google.com/maps?q=34.67181857536394,33.03551287400821",
			wantLat: "34.67181857536394",
			wantLon: "33.03551287400821",
		},
		{
			name:    "Place with exact coordinates (!8m2!3d!4d)",
			input:   "https://www.google.com/maps/place/Bubble+Park/@34.6745499,33.0347053,17z/data=!4m6!3m5!1s0x14e732ffa39cb58f:0xb66f6434bbebbbce!8m2!3d34.6716201!4d33.0354835",
			wantLat: "34.6716201",
			wantLon: "33.0354835",
		},
		{
			name:    "@ coordinates without exact match",
			input:   "https://www.google.com/maps/@55.755826,37.617300,15z",
			wantLat: "55.755826",
			wantLon: "37.617300",
		},
		{
			name:    "Search API format",
			input:   "https://www.google.com/maps/search/?api=1&query=51.5074,-0.1278",
			wantLat: "51.5074",
			wantLon: "-0.1278",
		},
		{
			name:    "maps.google.com with q parameter",
			input:   "https://maps.google.com/maps?q=48.8566,2.3522",
			wantLat: "48.8566",
			wantLon: "2.3522",
		},
		{
			name:    "Negative coordinates",
			input:   "https://www.google.com/maps?q=-33.8688,151.2093",
			wantLat: "-33.8688",
			wantLon: "151.2093",
		},
		{
			name:    "Plain coordinates (text)",
			input:   "34.6716201, 33.0354835",
			wantLat: "34.6716201",
			wantLon: "33.0354835",
		},
		{
			name:    "Plain coordinates without spaces",
			input:   "55.755826,37.617300",
			wantLat: "55.755826",
			wantLon: "37.617300",
		},
		{
			name:    "European format with comma as decimal separator",
			input:   "34,7476624, 33,1588385",
			wantLat: "34.7476624",
			wantLon: "33.1588385",
		},
		{
			name:    "European format with semicolon separator",
			input:   "34,7476624; 33,1588385",
			wantLat: "34.7476624",
			wantLon: "33.1588385",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := Parse(context.Background(), tt.input)
			if err != nil {
				t.Fatalf("Parse() unexpected error: %v", err)
			}
			if res.Lat != tt.wantLat {
				t.Errorf("Lat = %q, want %q", res.Lat, tt.wantLat)
			}
			if res.Lon != tt.wantLon {
				t.Errorf("Lon = %q, want %q", res.Lon, tt.wantLon)
			}
			if res.Query != "" {
				t.Errorf("Query = %q, want empty (coords path)", res.Query)
			}
		})
	}
}

func TestParse_Query(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantQuery string
	}{
		{
			name:      "Plain text address",
			input:     "Sea Breeze 2, Alkinoou 14",
			wantQuery: "Sea Breeze 2, Alkinoou 14",
		},
		{
			name:      "Place URL with name only",
			input:     "https://www.google.com/maps/place/Bubble+Park",
			wantQuery: "Bubble Park",
		},
		{
			name:      "Place URL with URL-encoded spaces",
			input:     "https://www.google.com/maps/place/Some%20Cool%20Place",
			wantQuery: "Some Cool Place",
		},
		{
			name:      "Search URL with address query (non-coords)",
			input:     "https://www.google.com/maps?q=Sea+Breeze+2,+Alkinoou+14",
			wantQuery: "Sea Breeze 2, Alkinoou 14",
		},
		{
			name:      "Search URL with query= param (non-coords)",
			input:     "https://www.google.com/maps/search/?api=1&query=Eiffel+Tower",
			wantQuery: "Eiffel Tower",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := Parse(context.Background(), tt.input)
			if err != nil {
				t.Fatalf("Parse() unexpected error: %v", err)
			}
			if res.Query != tt.wantQuery {
				t.Errorf("Query = %q, want %q", res.Query, tt.wantQuery)
			}
			if res.Lat != "" || res.Lon != "" {
				t.Errorf("expected empty Lat/Lon, got Lat=%q Lon=%q", res.Lat, res.Lon)
			}
		})
	}
}

func TestParse_Errors(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{
			name:    "Empty input",
			input:   "",
			wantErr: ErrEmptyInput,
		},
		{
			name:    "Whitespace only",
			input:   "   ",
			wantErr: ErrEmptyInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(context.Background(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Parse() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestParse_ShortURL(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network-dependent test in -short mode")
	}
	res, err := Parse(context.Background(), "https://maps.app.goo.gl/F6X1mF216G1kbuWy7")
	if err != nil {
		t.Skipf("network unavailable or short-URL service changed: %v", err)
	}
	// Either coords or a query — both acceptable outcomes for short URLs;
	// just ensure we got something non-empty back.
	if res.Lat == "" && res.Query == "" {
		t.Errorf("expected non-empty Result, got %+v", res)
	}
}
