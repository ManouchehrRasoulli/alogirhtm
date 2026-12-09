package day1

import "testing"

func TestPart1KOccurrenceMultiplySample1(t *testing.T) {
	t.Log(KOccurrenceMultiply(sample1, 3, NewNodeHeap(MaxFunc))) //186276
}

func TestPart1KOccurrenceMultiplyPuzzle(t *testing.T) {
	t.Log(KOccurrenceMultiply(puzzle, 3, NewNodeHeap(MaxFunc))) //687028804
}

func TestPart2KOccurrenceMultiplySample1(t *testing.T) {
	t.Log(KOccurrenceMultiply(sample1, 3, NewNodeHeap(MinFunc))) //193050
}

func TestPart2KOccurrenceMultiplyPuzzle(t *testing.T) {
	t.Log(KOccurrenceMultiply(puzzle, 3, NewNodeHeap(MinFunc))) //312967830
}
