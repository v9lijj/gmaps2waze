package gmaps

import "testing"

func TestBuildURL(t *testing.T) {
	tests := []struct {
		name string
		lat  string
		lon  string
		want string
	}{
		{
			name: "Positive coordinates",
			lat:  "34.7476624",
			lon:  "33.1588385",
			want: "https://www.google.com/maps?q=34.7476624,33.1588385",
		},
		{
			name: "Negative coordinates",
			lat:  "-33.8688",
			lon:  "151.2093",
			want: "https://www.google.com/maps?q=-33.8688,151.2093",
		},
		{
			name: "Mixed coordinates",
			lat:  "51.5074",
			lon:  "-0.1278",
			want: "https://www.google.com/maps?q=51.5074,-0.1278",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildURL(tt.lat, tt.lon)
			if got != tt.want {
				t.Errorf("BuildURL() = %v, want %v", got, tt.want)
			}
		})
	}
}
