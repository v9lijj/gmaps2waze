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
    searchCoordPattern = regexp.MustCompile(`/search/([0-9\.-]+),\s*\+?([0-9\.-]+)`)
)

func Parse(rawURL string) (lat, lon string, err error) {
    finalURL, err := expandShortURL(rawURL)
    if err != nil {
        return "", "", err
    }

    fmt.Printf("Расширенный URL: %s\n", finalURL)

    patterns := []struct {
        pattern *regexp.Regexp
        msg     string
    }{
        {searchCoordPattern, "Координаты из /search/lat,lon: lat=%s, lon=%s\n"},
        {exactCoordPattern, "Координаты из !8m2!3d!4d (точное местоположение): lat=%s, lon=%s\n"},
        {extraCoordPattern, "Координаты из !3d!4d: lat=%s, lon=%s\n"},
        {atCoordPattern, "Координаты из @lat,lon: lat=%s, lon=%s\n"},
    }

    for _, p := range patterns {
        if m := p.pattern.FindStringSubmatch(finalURL); len(m) == 3 {
            lat, lon = m[1], m[2]
            fmt.Printf(p.msg, lat, lon)
        return lat, lon, nil
    }
    }

    u, err := url.Parse(finalURL)
    if err != nil {
        return "", "", err
    }

    if q := u.Query().Get("q"); q != "" {
        parts := strings.Split(q, ",")
        if len(parts) >= 2 {
            lat, lon = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
            fmt.Printf("Координаты из query параметра: lat=%s, lon=%s\n", lat, lon)
            return lat, lon, nil
        }
    }

    if m := placeCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
        lat, lon = m[1], m[2]
        fmt.Printf("Координаты из /place/lat,lon: lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }

    parsedURL, err := url.Parse(finalURL)
    if err != nil {
        return "", "", err
    }

    pathParts := strings.Split(parsedURL.Path, "/")
    for i, part := range pathParts {
        if part == "search" && i < len(pathParts)-1 {
            searchQuery := strings.Split(pathParts[i+1], "?")[0]
            coords := strings.Split(searchQuery, ",")
            if len(coords) == 2 {
                lat, lon = strings.TrimSpace(coords[0]), strings.TrimSpace(strings.Replace(coords[1], "+", "", -1))
                fmt.Printf("Координаты из пути URL: lat=%s, lon=%s\n", lat, lon)
                return lat, lon, nil
            }
        }
    }

    fmt.Println("Не удалось извлечь координаты из URL:", finalURL)
    return "", "", errors.New("no coordinates found in URL")
}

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
