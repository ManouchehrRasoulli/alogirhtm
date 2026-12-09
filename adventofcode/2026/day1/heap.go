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

type NodeHeap []*Node

func NewNodeHeap() *NodeHeap {
	h := &NodeHeap{}
	heap.Init(h)
	return h
}

func (m *NodeHeap) Len() int {
	return len(*m)
}

func (m *NodeHeap) Less(i, j int) bool {
	return (*m)[i].Occurrence > (*m)[j].Occurrence
}

func (m *NodeHeap) Swap(i, j int) {
	(*m)[i], (*m)[j] = (*m)[j], (*m)[i]
	(*m)[i].Index = i
	(*m)[j].Index = j
}

func (m *NodeHeap) Push(x any) {
	xn := x.(*Node)
	xn.Index = m.Len()
	*m = append(*m, xn)
}

func (m *NodeHeap) Pop() any {
	old := *m
	n := len(old)
	node := old[n-1]
	node.Index = -1
	*m = old[0 : n-1]
	return node
}

func (m *NodeHeap) Update(node *Node, occurrence int) {
	node.Occurrence = occurrence
	heap.Fix(m, node.Index)
}

func (m *NodeHeap) String() string {
	var sb strings.Builder
	for _, n := range *m {
		sb.WriteString(fmt.Sprintf("->{id:%s, occurrence:%d, index:%d}", n.Id, n.Occurrence, n.Index))
	}
	return sb.String()
}

var _ heap.Interface = &NodeHeap{}
