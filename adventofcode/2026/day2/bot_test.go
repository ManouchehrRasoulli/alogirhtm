package day2

import (
	"strconv"
	"strings"
	"testing"
)

func TestExecutePart1Samples(t *testing.T) {
	var table []struct {
		name     string
		program  string
		expected int
	}
	for _, line := range strings.Split(sample, "\n") {
		sp := strings.Split(line, " ")
		program := sp[0]
		expected, _ := strconv.Atoi(sp[1])
		table = append(table, struct {
			name     string
			program  string
			expected int
		}{name: program, program: program, expected: expected})
	}

	for _, tt := range table {
		t.Run(tt.name, func(t *testing.T) {
			got := Execute(tt.program)
			if got != tt.expected {
				t.Errorf("Execute(%s) = got %d, expected %d", tt.program, got, tt.expected)
			}
			t.Logf("Execute(%s) = %d", tt.program, got)
		})
	}
}

func TestExecutePart1Puzzle(t *testing.T) {
	t.Log(Execute(puzzle)) //3368
}
