package day7

import "testing"

func TestParse(t *testing.T) {
	g := NewGraph()
	Parse(puzzle, g)
	t.Log(g.TopologicalSort())
	t.Log(g.GetNodeLat("H"))
	t.Log(g.InputEdges("G"))
	t.Log(g.GetEdge("H", "G"))
}
