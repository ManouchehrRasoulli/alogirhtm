package day6

import (
	"fmt"
	"math"
	"strings"
)

func Middle(input string) string {
	var (
		// general
		nodes   = make(map[string][]string)
		corners = make(map[string]struct{})

		// border bfs
		cp         = make(map[string][][]string)
		sc         = ""
		start, end string
	)

	// 1 - map nodes into graph
	for _, line := range strings.Split(input, "\n") {
		mp := strings.Split(line, "-")
		nd := mp[0]
		ngs := strings.Split(mp[1], ",")
		nodes[nd] = append(nodes[nd], ngs...)
		for _, ng := range ngs {
			nodes[ng] = append(nodes[ng], nd)
		}
	}

	// 2 - find the corners
	for node, ng := range nodes {
		if len(ng) == 2 {
			corners[node] = struct{}{}
			sc = node
		}
	}

	// 3 - we will do a bfs from each corner into each-other to find the border
	for node, _ := range corners {
		// path to other border
		var cdf func(seen map[string]struct{}, node string, start bool) []string
		cdf = func(seen map[string]struct{}, node string, start bool) []string {
			ngs := nodes[node]
			// reached other corner
			if len(ngs) == 2 && !start {
				return []string{node}
			}
			for _, ng := range ngs {
				if _, ok := seen[ng]; ok {
					continue
				}

				ngn := nodes[ng]
				if len(ngn) > 3 { // not a corner node
					continue
				}

				seen[ng] = struct{}{}
				return append([]string{node}, cdf(seen, ng, false)...)
			}
			return nil
		}

		ng := nodes[node]
		_ = ng
		seen := map[string]struct{}{
			node: {},
		}

		for i := 0; i < len(ng); i++ {
			p := cdf(seen, node, true)
			cp[node] = append(cp[node], p)
		}
	}

	// 4 - find the opposite corner nodes and then start bfs from corner middle nodes toward other border middle node
	ip := make(map[string]struct{})
	for _, path := range cp[sc] {
		ip[path[len(path)-1]] = struct{}{}
	}
	op := ""
	for node, _ := range corners {
		if _, ok := ip[node]; !ok && node != sc {
			op = node
			break
		}
	}

	for _, p1 := range cp[sc] {
		for _, p2 := range cp[op] {
			// Opposite sides must not share a corner.
			if p1[len(p1)-1] == p2[len(p2)-1] {
				continue
			}

			start = p1[len(p1)/2]
			end = p2[len(p2)/2]
			break
		}
		if start != "" {
			break
		}
	}

	// 5 - bfs from start to end and return the middle point
	queue := []string{start}
	seen := map[string]struct{}{start: {}}
	parent := make(map[string]string)
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if node == end {
			break
		}
		for _, ng := range nodes[node] {
			if _, ok := seen[ng]; ok {
				continue
			}

			seen[ng] = struct{}{}
			parent[ng] = node
			queue = append(queue, ng)
		}
	}

	// Reconstruct path from end to start.
	var path []string
	for node := end; node != ""; node = parent[node] {
		path = append(path, node)
		if node == start {
			break
		}
	}
	if path[len(path)-1] != start {
		return ""
	}

	return path[len(path)/2]
}

func Coordinates(input string) string {
	nodes := make(map[string][]string)

	// 1 - build graph
	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		mp := strings.Split(line, "-")
		nd := mp[0]
		ngs := strings.Split(mp[1], ",")

		nodes[nd] = append(nodes[nd], ngs...)
		for _, ng := range ngs {
			nodes[ng] = append(nodes[ng], nd)
		}
	}

	// 2 - find corners and grid size
	var corners []string

	for node, ngs := range nodes {
		if len(ngs) == 2 {
			corners = append(corners, node)
		}
	}

	n := int(math.Sqrt(float64(len(nodes))))
	if n*n != len(nodes) || len(corners) != 4 {
		return ""
	}

	// 3 - bfs from each corner
	bfs := func(start string) map[string]int {
		dist := map[string]int{start: 0}
		queue := []string{start}

		for len(queue) > 0 {
			node := queue[0]
			queue = queue[1:]

			for _, ng := range nodes[node] {
				if _, ok := dist[ng]; ok {
					continue
				}

				dist[ng] = dist[node] + 1
				queue = append(queue, ng)
			}
		}

		return dist
	}

	// 4 - identify opposite and adjacent corners
	d0 := bfs(corners[0])

	_ = corners[0]
	c1, c2, c3 := "", "", ""

	for _, corner := range corners[1:] {
		switch d0[corner] {
		case 2 * (n - 1):
			c3 = corner
		default:
			if c1 == "" {
				c1 = corner
			} else {
				c2 = corner
			}
		}
	}

	if c1 == "" || c2 == "" || c3 == "" {
		return ""
	}

	d1 := bfs(c1)
	d2 := bfs(c2)

	// 5 - reconstruct arbitrary grid coordinates
	coords := make(map[string][2]int)

	for node := range nodes {
		x := (d0[node] + d2[node] - (n - 1)) / 2
		y := (d0[node] + d1[node] - (n - 1)) / 2

		coords[node] = [2]int{x, y}
	}

	// 6 - try all 8 orientations
	transform := []func(int, int) (int, int){
		func(x, y int) (int, int) { return x, y },
		func(x, y int) (int, int) { return n - 1 - x, y },
		func(x, y int) (int, int) { return x, n - 1 - y },
		func(x, y int) (int, int) { return n - 1 - x, n - 1 - y },
		func(x, y int) (int, int) { return y, x },
		func(x, y int) (int, int) { return n - 1 - y, x },
		func(x, y int) (int, int) { return y, n - 1 - x },
		func(x, y int) (int, int) { return n - 1 - y, n - 1 - x },
	}

	anchors := map[string][2]int{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}

	p1 := coords["1"]

	for _, apply := range transform {
		x1, y1 := apply(p1[0], p1[1])

		// translation required to place node 1
		dx := 47 - x1
		dy := 30 - y1

		valid := true

		for node, expected := range anchors {
			p := coords[node]
			x, y := apply(p[0], p[1])

			if x+dx != expected[0] || y+dy != expected[1] {
				valid = false
				break
			}
		}

		if !valid {
			continue
		}

		// 7 - calculate target coordinates
		p := coords["2026"]
		x, y := apply(p[0], p[1])

		return fmt.Sprintf("%d,%d", x+dx, y+dy)
	}

	return ""
}
