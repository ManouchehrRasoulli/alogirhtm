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

func TestCalculateSamplePart2(t *testing.T) {
	instructions := Parse(sample)
	val := CalculateAll(instructions)
	if val != 35332647 {
		t.Fatalf("CalculateAll() = %d, want 35332647", val)
	}
}

func TestCalculatePuzzlePart2(t *testing.T) {
	instructions := Parse(puzzle)
	val := CalculateAll(instructions)
	t.Log(val) //41269647
}
