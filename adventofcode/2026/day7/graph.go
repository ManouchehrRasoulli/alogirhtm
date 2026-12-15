package day7

import "fmt"

type Graph struct {
	Edges    map[string][]string
	InDegree map[string]int
}

func NewGraph() *Graph {
	return &Graph{
		Edges:    make(map[string][]string),
		InDegree: make(map[string]int),
	}
}

func (g *Graph) AddEdge(from, to string) {
	g.Edges[from] = append(g.Edges[from], to)
	if _, ok := g.InDegree[from]; !ok {
		g.InDegree[from] = 0
	}
	if _, ok := g.InDegree[to]; !ok {
		g.InDegree[to] = 0
	}
	g.InDegree[to]++
}

func (g *Graph) TopologicalSort() ([]string, error) {
	inDegree := make(map[string]int)
	for node := range g.InDegree {
		inDegree[node] = g.InDegree[node]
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
		for _, ng := range g.Edges[node] {
			inDegree[ng]--

			if inDegree[ng] == 0 {
				queue = append(queue, ng)
			}
		}
	}

	if len(result) != len(g.InDegree) {
		return nil, fmt.Errorf("cycle detected")
	}

	return result, nil
}
