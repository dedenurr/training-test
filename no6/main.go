package main

import (
	"container/heap"
	"fmt"
)

// Min-heap definition
type MinHeap []int

func (h MinHeap) Len() int            { return len(h) }
func (h MinHeap) Less(i, j int) bool  { return h[i] < h[j] }
func (h MinHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *MinHeap) Push(x interface{}) { *h = append(*h, x.(int)) }
func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	val := old[n-1]
	*h = old[:n-1]
	return val
}

func getMinimumPenalty(quantity []int, m int) int64 {
	h := &MinHeap{}
	heap.Init(h)

	// Push only positive quantities
	for _, q := range quantity {
		if q > 0 {
			heap.Push(h, q)
		}
	}

	var totalPenalty int64 = 0

	for m > 0 && h.Len() > 0 {
		// Take smallest quantity
		x := heap.Pop(h).(int)
		totalPenalty += int64(x)
		x--

		// If still has items, push back
		if x > 0 {
			heap.Push(h, x)
		}

		m--
	}

	return totalPenalty
}

func main() {
	q := []int{4, 1, 5}
	m := 4

	fmt.Println(getMinimumPenalty(q, m)) // Expected 10
}
