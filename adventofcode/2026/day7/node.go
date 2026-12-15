package day7

type Node struct {
	id  string
	loc [2]int

	dif    [2]int
	md     string
	middle *Node

	lf    string
	rf    string
	left  *Node
	right *Node
}

func NewNodeAt(id string, loc [2]int) *Node {
	return &Node{
		id:  id,
		loc: loc,
	}
}

func NewNodeFrom(id string, dif [2]int, md string) *Node {
	return &Node{
		id:  id,
		dif: dif,
		md:  md,
	}
}

func NewNodeBetween(id string, a, b string) *Node {
	return &Node{
		id: id,
		lf: a,
		rf: b,
	}
}
