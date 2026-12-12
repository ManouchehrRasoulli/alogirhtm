package day5

import (
	"strconv"
	"testing"
)

func TestDowncast(t *testing.T) {
	tests := []struct {
		name   string
		source int
		base   int
		dest   int
	}{
		{
			name:   "125 -8> 175",
			source: 125,
			base:   8,
			dest:   175,
		},
		{
			name:   "900 -8> 1605",
			source: 900,
			base:   8,
			dest:   1604,
		},
		{
			name:   "1605 -10> 3105",
			source: 1605,
			base:   8,
			dest:   3105,
		},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.source), func(t *testing.T) {
			got := Downcast(tt.source, tt.base)
			if got != tt.dest {
				t.Errorf("Downcast(%d, %d) got %d, want %d", tt.source, tt.base, got, tt.dest)
			}
			src, _ := strconv.ParseInt(strconv.Itoa(tt.dest), tt.base, 64)
			if int(src) != tt.source {
				t.Errorf("Revert(%d, %d) got %d, want %d", tt.source, tt.base, src, tt.source)
			}
		})
	}
}
