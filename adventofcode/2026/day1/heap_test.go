package day1

import (
	"container/heap"
	"testing"
)

func TestNodeHeapIndexConsistency(t *testing.T) {
	h := NewNodeHeap()

	nodes := []*Node{
		{Id: "A", Occurrence: 10},
		{Id: "B", Occurrence: 50},
		{Id: "C", Occurrence: 20},
		{Id: "D", Occurrence: 40},
		{Id: "E", Occurrence: 30},
	}

	for _, node := range nodes {
		heap.Push(h, node)
		assertHeapInvariant(t, h)
	}

	// Update several nodes.
	h.Update(nodes[0], 100)
	assertHeapInvariant(t, h)

	h.Update(nodes[3], 1)
	assertHeapInvariant(t, h)

	h.Update(nodes[2], 200)
	assertHeapInvariant(t, h)

	// Remove elements one by one.
	for h.Len() > 0 {
		node := heap.Pop(h).(*Node)

		if node.Index != -1 {
			t.Errorf("node %s index should be -1, got %d",
				node.Id, node.Index)
		}

		assertHeapInvariant(t, h)
	}
}

func TestNodeHeapString(t *testing.T) {
	h := NewNodeHeap()

	heap.Push(h, &Node{Id: "A", Occurrence: 10})
	heap.Push(h, &Node{Id: "B", Occurrence: 20})

	expected := "->{id:B, occurrence:20, index:0}" +
		"->{id:A, occurrence:10, index:1}"

	if got := h.String(); got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}

func assertHeapInvariant(t *testing.T, h *NodeHeap) {
	t.Helper()

	for i, node := range *h {
		// Every node must know its actual position.
		if node.Index != i {
			t.Errorf(
				"invalid index: node %s has index %d, expected %d",
				node.Id, node.Index, i,
			)
		}

		// Max-heap property: parent >= children.
		left := 2*i + 1
		right := 2*i + 2

		if left < h.Len() && (*h)[i].Occurrence < (*h)[left].Occurrence {
			t.Errorf(
				"heap invariant violated: parent %s (%d) < left child %s (%d)",
				(*h)[i].Id,
				(*h)[i].Occurrence,
				(*h)[left].Id,
				(*h)[left].Occurrence,
			)
		}

		if right < h.Len() && (*h)[i].Occurrence < (*h)[right].Occurrence {
			t.Errorf(
				"heap invariant violated: parent %s (%d) < right child %s (%d)",
				(*h)[i].Id,
				(*h)[i].Occurrence,
				(*h)[right].Id,
				(*h)[right].Occurrence,
			)
		}
	}
}
