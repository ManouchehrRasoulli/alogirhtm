package day1

import (
	"container/heap"
	"strconv"
	"strings"
)

func TopKOccurrenceMultiply(input string, k int) int {
	var (
		mp   = make(map[string]*Node)
		h    = NewNodeHeap()
		topK = make([]*Node, 0)
		mlt  = 1
	)

	for _, line := range strings.Split(input, "\n") {
		if nd, ok := mp[line]; ok {
			h.Update(nd, nd.Occurrence+1)
		} else {
			nd = &Node{
				Id:         strings.Trim(line, "\n"),
				Occurrence: 1,
			}
			mp[line] = nd
			heap.Push(h, nd)
		}
	}

	// pull top k items
	for i := 0; i < k && h.Len() > 0; i++ {
		topK = append(topK, heap.Pop(h).(*Node))
	}

	for _, nd := range topK {
		in, err := strconv.ParseInt(nd.Id, 10, 64)
		if err != nil {
			panic(err)
		}
		mlt *= int(in)
	}

	return mlt
}
