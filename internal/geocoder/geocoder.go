// Package geocoder resolves place names and addresses to coordinates
// via the Google Geocoding API.
package geocoder

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// ErrNoResults is returned when the geocoder cannot resolve the query.
var ErrNoResults = errors.New("no geocoding results")

const (
	defaultEndpoint = "https://maps.googleapis.com/maps/api/geocode/json"
	defaultTimeout  = 10 * time.Second
)

// Google calls the Google Geocoding API to resolve queries to coordinates.
// It is safe for concurrent use.
type Google struct {
	apiKey   string
	endpoint string
	language string
	region   string
	client   *http.Client

	mu    sync.RWMutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	lat, lon string
}

// Option configures a Google geocoder.
type Option func(*Google)

// WithEndpoint overrides the API endpoint (useful for tests).
func WithEndpoint(endpoint string) Option {
	return func(g *Google) { g.endpoint = endpoint }
}

// WithLanguage sets the language hint for geocoding results.
func WithLanguage(lang string) Option {
	return func(g *Google) { g.language = lang }
}

// WithRegion sets the region bias (ccTLD) for geocoding results.
func WithRegion(region string) Option {
	return func(g *Google) { g.region = region }
}

// NewGoogle constructs a Google geocoder. The API key must be non-empty;
// otherwise NewGoogle returns an error.
func NewGoogle(apiKey string, opts ...Option) (*Google, error) {
	if apiKey == "" {
		return nil, errors.New("geocoder: API key is required")
	}
	g := &Google{
		apiKey:   apiKey,
		endpoint: defaultEndpoint,
		client:   &http.Client{Timeout: defaultTimeout},
		cache:    make(map[string]cacheEntry),
	}
	for _, opt := range opts {
		opt(g)
	}
	return g, nil
}

// Resolve looks up the given query and returns latitude and longitude as strings.
// Results are cached in memory; subsequent identical queries do not hit the API.
func (g *Google) Resolve(ctx context.Context, query string) (lat, lon string, err error) {
	if query == "" {
		return "", "", errors.New("geocoder: empty query")
	}

	if lat, lon, ok := g.cacheGet(query); ok {
		return lat, lon, nil
	}

	reqURL, err := g.buildURL(query)
	if err != nil {
		return "", "", fmt.Errorf("geocoder: build URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return "", "", fmt.Errorf("geocoder: build request: %w", err)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("geocoder: http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("geocoder: unexpected HTTP status %d", resp.StatusCode)
	}

	var body geocodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", "", fmt.Errorf("geocoder: decode response: %w", err)
	}

	switch body.Status {
	case "OK":
		// fall through
	case "ZERO_RESULTS":
		return "", "", ErrNoResults
	default:
		msg := body.Status
		if body.ErrorMessage != "" {
			msg = fmt.Sprintf("%s (%s)", body.Status, body.ErrorMessage)
		}
		return "", "", fmt.Errorf("geocoder: API status %s", msg)
	}

	if len(body.Results) == 0 {
		return "", "", ErrNoResults
	}

	loc := body.Results[0].Geometry.Location
	lat = strconv.FormatFloat(loc.Lat, 'f', -1, 64)
	lon = strconv.FormatFloat(loc.Lng, 'f', -1, 64)

	g.cacheSet(query, lat, lon)
	return lat, lon, nil
}

func (g *Google) buildURL(query string) (string, error) {
	u, err := url.Parse(g.endpoint)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("address", query)
	q.Set("key", g.apiKey)
	if g.language != "" {
		q.Set("language", g.language)
	}
	if g.region != "" {
		q.Set("region", g.region)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (g *Google) cacheGet(query string) (lat, lon string, ok bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	entry, ok := g.cache[query]
	if !ok {
		return "", "", false
	}
	return entry.lat, entry.lon, true
}

func (g *Google) cacheSet(query, lat, lon string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.cache[query] = cacheEntry{lat: lat, lon: lon}
}

// geocodeResponse mirrors the subset of the Geocoding API response we use.
type geocodeResponse struct {
	Status       string          `json:"status"`
	ErrorMessage string          `json:"error_message,omitempty"`
	Results      []geocodeResult `json:"results"`
}

type geocodeResult struct {
	Geometry geocodeGeometry `json:"geometry"`
}

type geocodeGeometry struct {
	Location geocodeLocation `json:"location"`
}

type geocodeLocation struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}
