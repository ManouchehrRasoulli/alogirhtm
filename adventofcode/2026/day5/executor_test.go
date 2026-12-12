package day5

import (
	"testing"
)

func TestCalculateSamplePart1(t *testing.T) {
	instructions := Parse(sample)
	val := Calculate(instructions)
	if val != 4268 {
		t.Fatalf("Calculate() = %d, want 4268", val)
	}
}

func TestCalculatePuzzlePart1(t *testing.T) {
	instructions := Parse(puzzle)
	val := Calculate(instructions)
	t.Log(val) //17952
}
