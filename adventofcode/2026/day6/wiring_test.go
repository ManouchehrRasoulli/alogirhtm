package day6

import "testing"

func TestMiddleSamplePart1(t *testing.T) {
	t.Log(Middle(sample)) //6
}

func TestMiddlePuzzlePart1(t *testing.T) {
	t.Log(Middle(puzzle)) //1196
}

func TestCoordinatesPuzzlePart2(t *testing.T) {
	t.Log(Coordinates(puzzle)) //46,40
}
