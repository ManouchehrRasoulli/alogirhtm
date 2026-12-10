package day2

import "testing"

func TestExecutePart1Samples(t *testing.T) {
	table := []struct {
		name     string
		program  string
		expected int
	}{
		{
			name:     "obbvb",
			program:  "obbvb",
			expected: 16,
		},
		{
			name:     "roygbv",
			program:  "roygbv",
			expected: 11,
		},
		{
			name:     "vbgyor",
			program:  "vbgyor",
			expected: 30,
		},
		{
			name:     "vvvvvv",
			program:  "vvvvvv",
			expected: 35,
		},
	}
	for _, tt := range table {
		t.Run(tt.name, func(t *testing.T) {
			got := Execute(tt.program)
			if got != tt.expected {
				t.Errorf("Execute(%s) = got %d, expected %d", tt.program, got, tt.expected)
			}
		})
	}
}

func TestExecutePart1Puzzle(t *testing.T) {
	t.Log(Execute(puzzle)) //3368
}
