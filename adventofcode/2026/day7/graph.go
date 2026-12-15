package day7

import "fmt"

type Edge struct {
	to  string
	dif [2]int
}

type Graph struct {
	edges    map[string][]Edge
	inDegree map[string]int
	inEdges  map[string][]string
	nodes    map[string][2]int
}

func NewGraph() *Graph {
	return &Graph{
		edges:    make(map[string][]Edge),
		inDegree: make(map[string]int),
		inEdges:  make(map[string][]string),
		nodes:    make(map[string][2]int),
	}
}

func (g *Graph) AddNode(node string, lat [2]int) {
	if _, ok := g.nodes[node]; !ok {
		g.nodes[node] = lat
	}
}

func (g *Graph) GetNodeLat(a string) [2]int {
	return g.nodes[a]
}

func (g *Graph) InputEdges(to string) []string {
	return g.inEdges[to]
}

func (g *Graph) GetEdge(from, to string) [2]int {
	for _, edge := range g.edges[from] {
		if edge.to == to {
			return edge.dif
		}
	}
	return [2]int{-1, -1}
}

func (g *Graph) AddEdge(from, to string, dif [2]int) {
	g.edges[from] = append(g.edges[from], Edge{to: to, dif: dif})
	g.inEdges[to] = append(g.inEdges[to], from)
	if _, ok := g.inDegree[from]; !ok {
		g.inDegree[from] = 0
	}
	if _, ok := g.inDegree[to]; !ok {
		g.inDegree[to] = 0
	}
	g.inDegree[to]++
}

func (g *Graph) TopologicalSort() ([]string, error) {
	inDegree := make(map[string]int)
	for node := range g.inDegree {
		inDegree[node] = g.inDegree[node]
	}

	queue := make([]string, 0)
	for node, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, node)
		}
	}

	result := make([]string, 0)

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		result = append(result, node)
		for _, ng := range g.edges[node] {
			inDegree[ng.to]--
			if inDegree[ng.to] == 0 {
				queue = append(queue, ng.to)
			}
		}
	}

	if len(result) != len(g.inDegree) {
		return nil, fmt.Errorf("cycle detected")
	}

	return result, nil
}
