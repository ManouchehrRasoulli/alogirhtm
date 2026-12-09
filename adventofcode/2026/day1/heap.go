package day1

import (
	"container/heap"
	"fmt"
	"strings"
)

type Node struct {
	Id         string
	Occurrence int
	Index      int
}

func MaxFunc(a, b *Node) bool {
	return a.Occurrence > b.Occurrence
}

func MinFunc(a, b *Node) bool {
	return a.Occurrence < b.Occurrence
}

type NodeHeap struct {
	nodes   []*Node
	cmpFunc func(a, b *Node) bool
}

func NewNodeHeap(cmfFunc func(a, b *Node) bool) *NodeHeap {
	h := &NodeHeap{
		nodes:   make([]*Node, 0),
		cmpFunc: cmfFunc,
	}
	heap.Init(h)
	return h
}

func (m *NodeHeap) Len() int {
	return len(m.nodes)
}

func (m *NodeHeap) Less(i, j int) bool {
	return m.cmpFunc(m.nodes[i], m.nodes[j])
}

func (m *NodeHeap) Swap(i, j int) {
	m.nodes[i], m.nodes[j] = m.nodes[j], m.nodes[i]
	m.nodes[i].Index = i
	m.nodes[j].Index = j
}

func (m *NodeHeap) Push(x any) {
	xn := x.(*Node)
	xn.Index = m.Len()
	m.nodes = append(m.nodes, xn)
}

func (m *NodeHeap) Pop() any {
	old := m.nodes
	n := len(old)
	node := old[n-1]
	node.Index = -1
	m.nodes = old[0 : n-1]
	return node
}

func (m *NodeHeap) Update(node *Node, occurrence int) {
	node.Occurrence = occurrence
	heap.Fix(m, node.Index)
}

func (m *NodeHeap) String() string {
	var sb strings.Builder
	for _, n := range m.nodes {
		sb.WriteString(fmt.Sprintf("->{id:%s, occurrence:%d, index:%d}", n.Id, n.Occurrence, n.Index))
	}
	return sb.String()
}

var _ heap.Interface = &NodeHeap{}
