package gmaps

import "fmt"

// BuildURL creates a Google Maps link for given coordinates
func BuildURL(lat, lon string) string {
	return fmt.Sprintf("https://www.google.com/maps?q=%s,%s", lat, lon)
}
