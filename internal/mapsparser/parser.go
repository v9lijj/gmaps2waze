// Package mapsparser extracts coordinates or a search query from a Google Maps URL or plain text.
package mapsparser

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Result is the outcome of parsing a Google Maps URL or plain-text input.
// Either Lat/Lon are set (exact coordinates found), or Query is set
// (place name / address that needs geocoding).
type Result struct {
	Lat   string
	Lon   string
	Query string
}

var (
	atCoordPattern     = regexp.MustCompile(`@([0-9\.-]+),([0-9\.-]+)`)
	placeCoordPattern  = regexp.MustCompile(`/place/([0-9\.-]+),([0-9\.-]+)`)
	extraCoordPattern  = regexp.MustCompile(`!3d([0-9\.-]+)!4d([0-9\.-]+)`)
	exactCoordPattern  = regexp.MustCompile(`!8m2!3d([0-9\.-]+)!4d([0-9\.-]+)`)
	searchCoordPattern = regexp.MustCompile(`/search/([0-9\.-]+),\s*\+?([0-9\.-]+)`)
)

const expandTimeout = 15 * time.Second

// ErrEmptyInput is returned when the input is empty.
var ErrEmptyInput = errors.New("empty input")

// ErrNotFound is returned when neither coordinates nor a place name can be extracted.
var ErrNotFound = errors.New("no coordinates or place name found")

// Parse extracts coordinates or a search query from the given input.
// The input can be a Google Maps URL (short or long form) or plain text
// (coordinates or address).
func Parse(ctx context.Context, rawInput string) (Result, error) {
	rawInput = strings.TrimSpace(rawInput)
	if rawInput == "" {
		return Result{}, ErrEmptyInput
	}

	// Plain text input (not a URL): try coordinates first, otherwise treat as query.
	if !strings.HasPrefix(rawInput, "http") {
		if lat, lon, ok := parsePlainCoords(rawInput); ok {
			return Result{Lat: lat, Lon: lon}, nil
		}
		return Result{Query: rawInput}, nil
	}

	finalURL, err := expandShortURL(ctx, rawInput)
	if err != nil {
		return Result{}, fmt.Errorf("failed to expand URL: %w", err)
	}

	if lat, lon, ok := extractCoords(finalURL); ok {
		return Result{Lat: lat, Lon: lon}, nil
	}

	if query, ok := extractQuery(finalURL); ok {
		return Result{Query: query}, nil
	}

	return Result{}, fmt.Errorf("%w in URL: %s", ErrNotFound, finalURL)
}

// parsePlainCoords parses "lat,lon" style coordinate strings in several formats
// (US dot decimal, EU comma decimal, semicolon-separated).
func parsePlainCoords(text string) (lat, lon string, ok bool) {
	var parts []string

	switch {
	case strings.Contains(text, ";"):
		parts = strings.Split(text, ";")
	case strings.Contains(text, " "):
		if spaceParts := strings.Fields(text); len(spaceParts) == 2 {
			parts = spaceParts
		}
	case strings.Contains(text, ","):
		if commaParts := strings.Split(text, ","); len(commaParts) == 2 {
			parts = commaParts
		}
	}

	if len(parts) != 2 {
		return "", "", false
	}

	lat = normalizeCoordinate(parts[0])
	lon = normalizeCoordinate(parts[1])
	if !isValidCoordinate(lat) || !isValidCoordinate(lon) {
		return "", "", false
	}
	return lat, lon, true
}

// extractCoords tries every known coordinate pattern against the URL.
// Returns the first match; ok=false if nothing matched.
func extractCoords(finalURL string) (lat, lon string, ok bool) {
	patterns := []*regexp.Regexp{
		searchCoordPattern,
		exactCoordPattern,
		extraCoordPattern,
		atCoordPattern,
	}
	for _, p := range patterns {
		if m := p.FindStringSubmatch(finalURL); len(m) == 3 {
			return m[1], m[2], true
		}
	}

	u, err := url.Parse(finalURL)
	if err != nil {
		return "", "", false
	}

	if lat, lon, ok := coordsFromQueryParam(u); ok {
		return lat, lon, true
	}

	if m := placeCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
		return m[1], m[2], true
	}

	if lat, lon, ok := coordsFromPath(u); ok {
		return lat, lon, true
	}

	return "", "", false
}

func coordsFromQueryParam(u *url.URL) (lat, lon string, ok bool) {
	q := u.Query().Get("q")
	if q == "" {
		q = u.Query().Get("query")
	}
	if q == "" {
		return "", "", false
	}
	parts := strings.Split(q, ",")
	if len(parts) < 2 {
		return "", "", false
	}
	lat = strings.TrimSpace(parts[0])
	lon = strings.TrimSpace(parts[1])
	if !isValidCoordinate(lat) || !isValidCoordinate(lon) {
		return "", "", false
	}
	return lat, lon, true
}

func coordsFromPath(u *url.URL) (lat, lon string, ok bool) {
	pathParts := strings.Split(u.Path, "/")
	for i, part := range pathParts {
		if part != "search" || i >= len(pathParts)-1 {
			continue
		}
		searchSeg := strings.SplitN(pathParts[i+1], "?", 2)[0]
		coords := strings.Split(searchSeg, ",")
		if len(coords) != 2 {
			continue
		}
		lat = strings.TrimSpace(coords[0])
		lon = strings.TrimSpace(strings.ReplaceAll(coords[1], "+", ""))
		if isValidCoordinate(lat) && isValidCoordinate(lon) {
			return lat, lon, true
		}
	}
	return "", "", false
}

// extractQuery extracts a place name or address from a Google Maps URL
// when no coordinates are present. It looks at:
//  1. ?q= / ?query= parameter (URL-decoded automatically)
//  2. /place/<Name> path segment
//  3. /search/<Name> path segment
func extractQuery(finalURL string) (string, bool) {
	u, err := url.Parse(finalURL)
	if err != nil {
		return "", false
	}

	if q := strings.TrimSpace(u.Query().Get("q")); q != "" {
		return q, true
	}
	if q := strings.TrimSpace(u.Query().Get("query")); q != "" {
		return q, true
	}

	pathParts := strings.Split(u.Path, "/")
	for i, part := range pathParts {
		if (part != "place" && part != "search") || i >= len(pathParts)-1 {
			continue
		}
		name := pathParts[i+1]
		if name == "" {
			continue
		}
		decoded, err := url.QueryUnescape(name)
		if err != nil {
			decoded = name
		}
		decoded = strings.ReplaceAll(decoded, "+", " ")
		decoded = strings.TrimSpace(decoded)
		if decoded != "" {
			return decoded, true
		}
	}

	return "", false
}

// normalizeCoordinate trims trailing punctuation and converts EU-style comma
// decimal separators to dot.
func normalizeCoordinate(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, ", \t")
	s = strings.ReplaceAll(s, ",", ".")
	return s
}

func isValidCoordinate(s string) bool {
	_, err := strconv.ParseFloat(normalizeCoordinate(s), 64)
	return err == nil
}

// expandShortURL follows redirects to resolve short URLs (e.g. maps.app.goo.gl)
// into their full form. Uses context for timeout control and a browser-like
// User-Agent to avoid bot-detection consent pages.
func expandShortURL(ctx context.Context, rawURL string) (string, error) {
	reqCtx, cancel := context.WithTimeout(ctx, expandTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to build request: %w", err)
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; gmaps2waze/1.0)")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("unexpected status %d for %s", resp.StatusCode, rawURL)
	}

	return resp.Request.URL.String(), nil
}
