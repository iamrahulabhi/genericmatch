package engine

import "testing"

func TestPackPriceDifference(t *testing.T) {
	tests := []struct {
		name                 string
		brand, generic, want int64
		wantError            bool
	}{
		{"lower generic price", 12000, 8000, 4000, false},
		{"equal prices", 8000, 8000, 0, false},
		{"higher generic price", 7000, 8000, -1000, false},
		{"zero prices", 0, 0, 0, false},
		{"invalid brand price", -1, 0, 0, true},
		{"invalid generic price", 0, -1, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := PackPriceDifference(tt.brand, tt.generic)
			if got != tt.want || (err != nil) != tt.wantError {
				t.Fatalf("got (%d, %v), want (%d, error=%v)", got, err, tt.want, tt.wantError)
			}
		})
	}
}
