package waze

import "fmt"

// BuildURL creates a Waze navigation link for given coords
func BuildURL(lat, lon string) string {
    return fmt.Sprintf("https://waze.com/ul?ll=%s,%s&navigate=yes", lat, lon)
}
