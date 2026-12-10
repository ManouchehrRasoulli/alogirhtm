package day2

import "testing"

func TestDistance_obbvb(t *testing.T) {
	tests := []struct {
		name string
		a    byte
		b    byte
		want int
	}{
		{
			name: "Red to Orange",
			a:    Red,
			b:    Orange,
			want: 1,
		},
		{
			name: "Orange to Blue",
			a:    Orange,
			b:    Blue,
			want: 3,
		},
		{
			name: "Blue to Blue",
			a:    Blue,
			b:    Blue,
			want: 6,
		},
		{
			name: "Blue to Violet",
			a:    Blue,
			b:    Violet,
			want: 1,
		},
		{
			name: "Violet to Blue",
			a:    Violet,
			b:    Blue,
			want: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Distance(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("Distance(%s,%s) got = %v, want %v", string(tt.a), string(tt.b), got, tt.want)
			}
		})
	}
}

func TestDistance_roygbv(t *testing.T) {
	tests := []struct {
		name string
		a    byte
		b    byte
		want int
	}{
		{
			name: "Red to Red",
			a:    Red,
			b:    Red,
			want: 6,
		},
		{
			name: "Red to Orange",
			a:    Red,
			b:    Orange,
			want: 1,
		},
		{
			name: "Orange to Yellow",
			a:    Orange,
			b:    Yellow,
			want: 1,
		},
		{
			name: "Yellow to Green",
			a:    Yellow,
			b:    Green,
			want: 1,
		},
		{
			name: "Green to Blue",
			a:    Green,
			b:    Blue,
			want: 1,
		},
		{
			name: "Blue to Violet",
			a:    Blue,
			b:    Violet,
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Distance(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("Distance(%s,%s) got = %v, want %v", string(tt.a), string(tt.b), got, tt.want)
			}
		})
	}
}
