package day7

import "testing"

func TestParseGraph(t *testing.T) {
	g := NewGraph()
	ParseGraph(puzzle, g)
	t.Log(g.TopologicalSort())
	t.Log(g.GetNodeLat("H"))
	t.Log(g.InputEdges("G"))
	t.Log(g.GetEdge("H", "G"))
}
