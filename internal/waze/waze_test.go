package waze

import "testing"

func TestBuildURL(t *testing.T) {
    url := BuildURL("12.34", "56.78")
    want := "https://waze.com/ul?ll=12.34,56.78&navigate=yes"
    if url != want {
        t.Errorf("BuildURL() = %s, want %s", url, want)
    }
}
