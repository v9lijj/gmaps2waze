package config

import "testing"

func TestParseUserIDs(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want map[int64]struct{}
	}{
		{"empty", "", map[int64]struct{}{}},
		{"whitespace only", "   ", map[int64]struct{}{}},
		{"single id", "41928771", map[int64]struct{}{41928771: {}}},
		{
			name: "comma-separated",
			raw:  "41928771,123456789",
			want: map[int64]struct{}{41928771: {}, 123456789: {}},
		},
		{
			name: "tolerates whitespace and empty entries",
			raw:  " 41928771 , , 123 ",
			want: map[int64]struct{}{41928771: {}, 123: {}},
		},
		{
			name: "skips invalid entries",
			raw:  "41928771,not-a-number,123",
			want: map[int64]struct{}{41928771: {}, 123: {}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseUserIDs(tt.raw)
			if len(got) != len(tt.want) {
				t.Fatalf("len = %d, want %d (got=%v)", len(got), len(tt.want), got)
			}
			for id := range tt.want {
				if _, ok := got[id]; !ok {
					t.Errorf("missing id %d in result %v", id, got)
				}
			}
		})
	}
}
