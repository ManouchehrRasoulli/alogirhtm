package day1

import (
	"container/heap"
	"testing"
)

func TestNodeHeapString(t *testing.T) {
	h := NewNodeHeap(MaxFunc)

	heap.Push(h, &Node{Id: "A", Occurrence: 10})
	heap.Push(h, &Node{Id: "B", Occurrence: 20})

	expected := "->{id:B, occurrence:20, index:0}" +
		"->{id:A, occurrence:10, index:1}"

	if got := h.String(); got != expected {
		t.Errorf("expected %q, got %q", expected, got)
	}
}
