package main

import (
	"container/heap"
	"fmt"
	"prioqueue/internal/heaps"
	"prioqueue/internal/queue"
)

func main() {
	// first lets use the heap.Interface prioqueue to create a min-heap of ints
	minIntHeap := queue.NewIntHeapMin(5, 2, 8, 1)
	heap.Push(minIntHeap, 3) // insert, O(log n)
	heap.Push(minIntHeap, 16)
	heap.Push(minIntHeap, 2)

	for minIntHeap.Len() > 0 {
		fmt.Println(heap.Pop(minIntHeap)) // always removes the smallest, O(log n)
	}

	// next lets use the heap.Interface prioqueue to create a max-heap of ints
	maxIntHeap := queue.NewIntHeapMax(5, 2, 8, 1)
	heap.Push(maxIntHeap, 3) // insert, O(log n)
	heap.Push(maxIntHeap, 16)
	heap.Push(maxIntHeap, 2)

	for maxIntHeap.Len() > 0 {
		fmt.Println(heap.Pop(maxIntHeap)) // always removes the largest, O(log n)
	}

	handrolledMinHeap := heaps.NewMinHeap()
	handrolledMinHeap.Push(5)
	handrolledMinHeap.Push(2)
	handrolledMinHeap.Push(8)
	handrolledMinHeap.Push(1)
	handrolledMinHeap.Push(3)
	handrolledMinHeap.Push(16)
	handrolledMinHeap.Push(2)

	for {
		val, ok := handrolledMinHeap.Pop()
		if !ok {
			break
		}

		fmt.Println(val) // always removes the smallest, O(log n)
	}
}
