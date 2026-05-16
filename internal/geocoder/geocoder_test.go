package geocoder

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestNewGoogle_RequiresAPIKey(t *testing.T) {
	if _, err := NewGoogle(""); err == nil {
		t.Fatal("expected error for empty API key")
	}
}

func TestResolve_Success(t *testing.T) {
	const body = `{
		"status": "OK",
		"results": [{
			"geometry": {"location": {"lat": 34.6716201, "lng": 33.0354835}}
		}]
	}`
	srv := newTestServer(t, http.StatusOK, body, "")
	defer srv.Close()

	g := newTestGeocoder(t, srv.URL)
	lat, lon, err := g.Resolve(context.Background(), "Bubble Park")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if lat != "34.6716201" {
		t.Errorf("lat = %q, want 34.6716201", lat)
	}
	if lon != "33.0354835" {
		t.Errorf("lon = %q, want 33.0354835", lon)
	}
}

func TestResolve_PassesParameters(t *testing.T) {
	const body = `{"status":"OK","results":[{"geometry":{"location":{"lat":0,"lng":0}}}]}`
	var capturedQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	g, err := NewGoogle("test-key",
		WithEndpoint(srv.URL),
		WithLanguage("en"),
		WithRegion("cy"),
	)
	if err != nil {
		t.Fatalf("NewGoogle: %v", err)
	}

	if _, _, err := g.Resolve(context.Background(), "Some Place"); err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	checks := map[string]string{
		"address":  "Some+Place",
		"key":      "test-key",
		"language": "en",
		"region":   "cy",
	}
	for param, expected := range checks {
		if !strings.Contains(capturedQuery, param+"="+expected) {
			t.Errorf("expected %s=%s in query %q", param, expected, capturedQuery)
		}
	}
}

func TestResolve_ZeroResults(t *testing.T) {
	srv := newTestServer(t, http.StatusOK, `{"status":"ZERO_RESULTS","results":[]}`, "")
	defer srv.Close()

	g := newTestGeocoder(t, srv.URL)
	_, _, err := g.Resolve(context.Background(), "asdf garbage")
	if !errors.Is(err, ErrNoResults) {
		t.Errorf("expected ErrNoResults, got %v", err)
	}
}

func TestResolve_APIError(t *testing.T) {
	body := `{"status":"REQUEST_DENIED","error_message":"API key invalid"}`
	srv := newTestServer(t, http.StatusOK, body, "")
	defer srv.Close()

	g := newTestGeocoder(t, srv.URL)
	_, _, err := g.Resolve(context.Background(), "x")
	if err == nil {
		t.Fatal("expected error for REQUEST_DENIED")
	}
	if !strings.Contains(err.Error(), "REQUEST_DENIED") {
		t.Errorf("error should mention API status, got %v", err)
	}
}

func TestResolve_HTTPError(t *testing.T) {
	srv := newTestServer(t, http.StatusInternalServerError, "boom", "")
	defer srv.Close()

	g := newTestGeocoder(t, srv.URL)
	_, _, err := g.Resolve(context.Background(), "x")
	if err == nil {
		t.Fatal("expected error for HTTP 500")
	}
}

func TestResolve_EmptyQuery(t *testing.T) {
	g := newTestGeocoder(t, "http://unused")
	if _, _, err := g.Resolve(context.Background(), ""); err == nil {
		t.Error("expected error for empty query")
	}
}

func TestResolve_CachesResults(t *testing.T) {
	const body = `{"status":"OK","results":[{"geometry":{"location":{"lat":1.0,"lng":2.0}}}]}`
	var hits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&hits, 1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	g := newTestGeocoder(t, srv.URL)
	for i := 0; i < 3; i++ {
		if _, _, err := g.Resolve(context.Background(), "same query"); err != nil {
			t.Fatalf("Resolve: %v", err)
		}
	}
	if got := atomic.LoadInt64(&hits); got != 1 {
		t.Errorf("expected 1 API hit (rest from cache), got %d", got)
	}
}

func newTestServer(t *testing.T, status int, body, _ string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func newTestGeocoder(t *testing.T, endpoint string) *Google {
	t.Helper()
	g, err := NewGoogle("test-key", WithEndpoint(endpoint))
	if err != nil {
		t.Fatalf("NewGoogle: %v", err)
	}
	return g
}
