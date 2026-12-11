package day4

import (
	"strconv"
	"strings"
	"testing"
)

func TestRequiredInstructionsPart1Sample(t *testing.T) {
	type test struct {
		name     string
		code     string
		expected int
	}

	var tests []test
	for _, line := range strings.Split(sample, "\n") {
		items := strings.Split(line, " ")
		code := items[0]
		expected, _ := strconv.Atoi(items[1])
		tests = append(tests, test{
			name:     code,
			code:     code,
			expected: expected,
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RequiredInstructions(tt.code)
			if got != tt.expected {
				t.Errorf("RequiredInstructionsPart1(%q) got %d, want %d", tt.code, got, tt.expected)
				return
			}
			t.Logf("RequiredInstructionsPart1(%q) got %d", tt.code, got)
		})
	}
}

func TestRequiredInstructionsPart1Puzzle(t *testing.T) {
	total := 0
	for _, line := range strings.Split(puzzle, "\n") {
		total += RequiredInstructions(line)
	}
	t.Log(total) //8064
}

func TestRequiredInstructionsPart2Puzzle(t *testing.T) {
	noNewLine := strings.Replace(puzzle, "\n", "", -1)
	t.Log(RequiredInstructions(noNewLine)) //1640
}
