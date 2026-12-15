package day7

const shovel = "SHOVEL"

func ShovelLocation(g *Graph) [2]int {
	// 1 - do a topological sorting
	sort, err := g.TopologicalSort()
	if err != nil {
		panic(err)
	}

	// 2 - compute geo dif
	for _, n := range sort {
		inEdges := g.InputEdges(n)
		switch len(inEdges) {
		case 0:
			continue
		case 1:
			// n is w[0],w[1] from f
			f := inEdges[0]
			fl := g.GetNodeLat(f)
			w := g.GetEdge(f, n)
			w[0], w[1] = w[0]+fl[0], w[1]+fl[1]
			g.AddNode(n, w)
		case 2:
			// n is between a and b
			a := inEdges[0]
			b := inEdges[1]
			al := g.GetNodeLat(a)
			bl := g.GetNodeLat(b)
			dif := [2]int{(al[0] + bl[0]) / 2, (al[1] + bl[1]) / 2}
			g.AddNode(n, dif)
		}
	}

	return g.GetNodeLat(shovel)
}
