package mapsparser

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var (
    atCoordPattern    = regexp.MustCompile(`@([0-9\.-]+),([0-9\.-]+)`)
    placeCoordPattern = regexp.MustCompile(`/place/([0-9\.-]+),([0-9\.-]+)`)
    extraCoordPattern = regexp.MustCompile(`!3d([0-9\.-]+)!4d([0-9\.-]+)`)
    exactCoordPattern = regexp.MustCompile(`!8m2!3d([0-9\.-]+)!4d([0-9\.-]+)`)
    searchCoordPattern = regexp.MustCompile(`/search/([0-9\.-]+),\s*\+?([0-9\.-]+)`)
)

// normalizeCoordinate нормализует координату, заменяя запятую на точку для десятичного разделителя
func normalizeCoordinate(s string) string {
    s = strings.TrimSpace(s)
    // Убираем trailing запятые и пробелы
    s = strings.Trim(s, ", \t")
    // Если в строке есть запятая, заменяем её на точку (европейский формат)
    s = strings.Replace(s, ",", ".", -1)
    return s
}

// isValidCoordinate проверяет, является ли строка валидной координатой
func isValidCoordinate(s string) bool {
    s = normalizeCoordinate(s)
    _, err := strconv.ParseFloat(s, 64)
    return err == nil
}

func Parse(rawURL string) (lat, lon string, err error) {
    // Проверяем, может быть это просто координаты в формате "lat, lon"
    rawURL = strings.TrimSpace(rawURL)
    if !strings.HasPrefix(rawURL, "http") {
        var parts []string

        // Определяем разделитель координат
        if strings.Contains(rawURL, ";") {
            // Европейский формат с точкой с запятой: "34,7476624; 33,1588385"
            parts = strings.Split(rawURL, ";")
        } else if strings.Contains(rawURL, " ") {
            // Формат с пробелом: "34,7476624, 33,1588385" или "34.7476624 33.1588385"
            spaceParts := strings.Fields(rawURL)
            if len(spaceParts) == 2 {
                parts = spaceParts
            }
        } else if strings.Contains(rawURL, ",") {
            // Классический формат: "34.7476624,33.1588385"
            commaParts := strings.Split(rawURL, ",")
            // Если ровно 2 части - это точка между координатами
            if len(commaParts) == 2 {
                parts = commaParts
            }
        }

        if len(parts) == 2 {
            lat, lon = normalizeCoordinate(parts[0]), normalizeCoordinate(parts[1])
            if isValidCoordinate(lat) && isValidCoordinate(lon) {
                fmt.Printf("Координаты из текста: lat=%s, lon=%s\n", lat, lon)
                return lat, lon, nil
            }
        }
    }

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

    // Проверяем параметры q и query, но только если они содержат валидные координаты
    queryParam := u.Query().Get("q")
    if queryParam == "" {
        queryParam = u.Query().Get("query")
    }
    if queryParam != "" {
        parts := strings.Split(queryParam, ",")
        if len(parts) >= 2 {
            lat, lon = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
            // Проверяем, что это действительно координаты, а не адрес
            if isValidCoordinate(lat) && isValidCoordinate(lon) {
                fmt.Printf("Координаты из query параметра: lat=%s, lon=%s\n", lat, lon)
                return lat, lon, nil
            }
            fmt.Printf("Параметр q/query содержит адрес, а не координаты: %s\n", queryParam)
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
                // Проверяем, что это действительно координаты
                if isValidCoordinate(lat) && isValidCoordinate(lon) {
                    fmt.Printf("Координаты из пути URL: lat=%s, lon=%s\n", lat, lon)
                    return lat, lon, nil
                }
            }
        }
    }

    fmt.Println("Не удалось извлечь координаты из URL:", finalURL)
    return "", "", errors.New("no coordinates found in URL")
}

func expandShortURL(rawURL string) (string, error) {
    client := &http.Client{
        CheckRedirect: func(req *http.Request, via []*http.Request) error {
            return nil
        },
    }

    resp, err := client.Get(rawURL)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusMovedPermanently && resp.StatusCode != http.StatusFound {
        return "", errors.New("failed to retrieve the expanded URL")
    }

    return resp.Request.URL.String(), nil
}
