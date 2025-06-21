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

// Parse extracts latitude and longitude from a Google Maps URL or a shortened goo.gl URL
func Parse(rawURL string) (lat, lon string, err error) {
    finalURL, err := expandShortURL(rawURL)
    if err != nil {
        return "", "", err
    }

    fmt.Printf("Расширенный URL: %s\n", finalURL)

    // 1) Проверка формата /search/lat,lon в пути
    if m := searchCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
        lat = m[1]
        lon = m[2]
        fmt.Printf("Координаты из /search/lat,lon: lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }

    // 2) Проверка формата !8m2!3d<lat>!4d<lon> (точные координаты объекта)
    if m := exactCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
        lat = m[1]
        lon = m[2]
        fmt.Printf("Координаты из !8m2!3d!4d (точное местоположение): lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }

    // 3) Проверка формата !3d<lat>!4d<lon>
    if m := extraCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
        lat = m[1]
        lon = m[2]
        fmt.Printf("Координаты из !3d!4d: lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }

    // 4) Проверка @lat,lon в URL
    if m := atCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
        lat = m[1]
        lon = m[2]
        fmt.Printf("Координаты из @lat,lon: lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }

    // 5) Проверка query параметра q=lat,lon
    u, err := url.Parse(finalURL)
    if err != nil {
        return "", "", err
    }
    if q := u.Query().Get("q"); q != "" {
        parts := strings.Split(q, ",")
        if len(parts) >= 2 {
            lat = strings.TrimSpace(parts[0])
            lon = strings.TrimSpace(parts[1])
            fmt.Printf("Координаты из query параметра: lat=%s, lon=%s\n", lat, lon)
            return lat, lon, nil
        }
    }

    // 6) Проверка /place/lat,lon в пути
    if m := placeCoordPattern.FindStringSubmatch(finalURL); len(m) == 3 {
        lat = m[1]
        lon = m[2]
        fmt.Printf("Координаты из /place/lat,lon: lat=%s, lon=%s\n", lat, lon)
        return lat, lon, nil
    }

    // 7) Ручной разбор пути URL для поиска координат
    parsedURL, err := url.Parse(finalURL)
    if err != nil {
        return "", "", err
    }

    pathParts := strings.Split(parsedURL.Path, "/")
    for i, part := range pathParts {
        if part == "search" && i < len(pathParts)-1 {
            searchQuery := pathParts[i+1]
            // Удаляем параметры запроса, если они есть
            if strings.Contains(searchQuery, "?") {
                searchQuery = strings.Split(searchQuery, "?")[0]
            }

            coords := strings.Split(searchQuery, ",")
            if len(coords) == 2 {
                lat = strings.TrimSpace(coords[0])
                lon = strings.TrimSpace(strings.Replace(coords[1], "+", "", -1))
                fmt.Printf("Координаты из пути URL: lat=%s, lon=%s\n", lat, lon)
                return lat, lon, nil
            }
        }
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
