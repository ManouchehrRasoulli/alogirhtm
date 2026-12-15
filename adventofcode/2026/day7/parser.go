package day7

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	atPattern      = regexp.MustCompile(`^(\w+) is at (\d+),(\d+)$`)
	offsetPattern  = regexp.MustCompile(`^(\w+) is ([+-]\d+),([+-]\d+) from (\w+)$`)
	betweenPattern = regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)
)

func ParseGraph(input string, g *Graph) {
	var (
		lines = strings.Split(input, "\n")
	)
	for _, line := range lines {
		switch {
		case atPattern.MatchString(line):
			param := atPattern.FindStringSubmatch(line)
			node := param[1]
			lat, _ := strconv.Atoi(param[2])
			lng, _ := strconv.Atoi(param[3])
			g.AddNode(node, [2]int{lat, lng})
		case offsetPattern.MatchString(line):
			param := offsetPattern.FindStringSubmatch(line)
			to := param[1]
			lat, _ := strconv.Atoi(param[2])
			lng, _ := strconv.Atoi(param[3])
			from := param[4]
			g.AddEdge(from, to, [2]int{lat, lng})
		case betweenPattern.MatchString(line):
			param := betweenPattern.FindStringSubmatch(line)
			to := param[1]
			fr1 := param[2]
			fr2 := param[3]
			g.AddEdge(fr1, to, [2]int{-1, -1})
			g.AddEdge(fr2, to, [2]int{-1, -1})
		default:
			panic("unknown sentence format: " + line)
		}
	}
}

func ParseNodes(input string) map[string]*Node {
	var (
		parent = make(map[string][]string)
		nodes  = make(map[string]*Node)
		lines  = strings.Split(input, "\n")
	)

	for _, line := range lines {
		switch {
		case atPattern.MatchString(line):
			param := atPattern.FindStringSubmatch(line)
		case offsetPattern.MatchString(line):
			param := offsetPattern.FindStringSubmatch(line)
		case betweenPattern.MatchString(line):
			param := betweenPattern.FindStringSubmatch(line)
		default:
			panic("unknown sentence format: " + line)
		}
	}

	return nodes
}
