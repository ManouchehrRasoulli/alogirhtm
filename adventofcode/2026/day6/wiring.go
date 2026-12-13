package day6

import (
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
