package mapsparser

import "testing"

func TestParse(t *testing.T) {
    cases := []struct{
        url      string
        wantLat  string
        wantLon  string
        wantErr  bool
    }{
        {"https://www.google.com/maps?q=12.34,56.78", "12.34", "56.78", false},
        {"https://www.google.com/maps/@12.34,56.78,17z", "12.34", "56.78", false},
        {"https://www.google.com/maps/place/12.34,56.78", "12.34", "56.78", false},
        {"https://invalid", "", "", true},
    }

    for _, c := range cases {
        lat, lon, err := Parse(c.url)
        if (err != nil) != c.wantErr {
            t.Errorf("Parse(%q) error = %v, wantErr %v", c.url, err, c.wantErr)
        }
        if lat != c.wantLat || lon != c.wantLon {
            t.Errorf("Parse(%q) = (%s,%s), want (%s,%s)", c.url, lat, lon, c.wantLat, c.wantLon)
        }
    }
}
