package day1

import "testing"

func TestTopKOccurrenceMultiplySample1(t *testing.T) {
	t.Log(TopKOccurrenceMultiply(sample1, 3)) //186276
}

func TestTopKOccurrenceMultiplyPuzzle(t *testing.T) {
	t.Log(TopKOccurrenceMultiply(puzzle, 3)) //687028804
}
