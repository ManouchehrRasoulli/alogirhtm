package day7

import "testing"

func TestShovelSamplePart1(t *testing.T) {
	g := NewGraph()
	ParseGraph(sample, g)
	t.Log(ShovelLocation(g)) //10185,13797
}

func TestShovelPuzzlePart1(t *testing.T) {
	g := NewGraph()
	ParseGraph(puzzle, g)
	t.Log(ShovelLocation(g)) //19621,15815
}
