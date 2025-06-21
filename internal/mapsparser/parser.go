package mapsparser

import (
    "errors"
    "fmt"
    "net/http"
    "net/url"
    "regexp"
    "strings"
)

var (
    atCoordPattern    = regexp.MustCompile(`@([0-9\.-]+),([0-9\.-]+)`)
    placeCoordPattern = regexp.MustCompile(`/place/([0-9\.-]+),([0-9\.-]+)`)
    extraCoordPattern = regexp.MustCompile(`!3d([0-9\.-]+)!4d([0-9\.-]+)`)
    exactCoordPattern = regexp.MustCompile(`!8m2!3d([0-9\.-]+)!4d([0-9\.-]+)`)
)

// Parse extracts latitude and longitude from a Google Maps URL or a shortened goo.gl URL
func Parse(rawURL string) (lat, lon string, err error) {
    finalURL, err := expandShortURL(rawURL)
    if err != nil {
        return "", "", err
    }

    // 1) Try to extract exact location coordinates (most accurate)
    if m := exactCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
        lat = m[1]
        lon = m[2]
        fmt.Printf("Координаты из !8m2!3d!4d (точное местоположение): lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }

    // 2) Try to extract coordinates from !3d!4d format
    if m := extraCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
        lat = m[1]
        lon = m[2]
        fmt.Printf("Координаты из !3d!4d: lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }

    // 3) Check query parameter q=lat,lon
    u, err := url.Parse(finalURL)
    if err != nil {
        return "", "", err
    }
    if q := u.Query().Get("q"); q != "" {
        parts := strings.Split(q, ",")
        if len(parts) >= 2 {
            lat = parts[0]
            lon = parts[1]
            fmt.Printf("Координаты из query параметра: lat=%s, lon=%s\n", lat, lon)
            return lat, lon, nil
        }
    }

    // 4) Check @lat,lon in path (map center, less accurate)
    if m := atCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
        lat = m[1]
        lon = m[2]
        fmt.Printf("Координаты из @lat,lon (центр карты): lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }

    // 5) Check /place/lat,lon in path
    if m := placeCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
        lat = m[1]
        lon = m[2]
        fmt.Printf("Координаты из /place/lat,lon: lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }

    fmt.Println("Не удалось извлечь координаты из URL:", finalURL)
    return "", "", errors.New("no coordinates found in URL")
}

// expandShortURL выполняет HTTP GET запрос, чтобы получить конечный URL
func expandShortURL(rawURL string) (string, error) {
    resp, err := http.Get(rawURL)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return "", errors.New("failed to retrieve the expanded URL")
    }

    return resp.Request.URL.String(), nil
}
