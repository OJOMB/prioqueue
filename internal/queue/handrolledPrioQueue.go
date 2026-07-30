package queue

type MinHeap struct {
	data []int
}

func (mh *MinHeap) Push(i int) {
	mh.data = append(mh.data, i)
	mh.up(len(mh.data) - 1)
}

// Pop. WHEN YOU POP YOU GET THE TOP AND YOU JUST CAN'T STOP!
func (mh *MinHeap) Pop() (int, bool) {
	if len(mh.data) == 0 {
		return 0, false
	}

	top := mh.data[0]
	last := len(mh.data) - 1

	// move the last element to the top and shrink the slice
	mh.data[0] = mh.data[last]
	// shrink the slice to remove the last element
	mh.data = mh.data[:last]

	// bubble down the new top element to restore the heap property
	mh.down(0)

	return top, true
}

// up bubbles a newly-inserted element toward the root until it's no longer smaller than its parent.
func (mh *MinHeap) up(i int) {
	for i > 0 {
		// parent is the index of the parent of the element at index i
		// this works because heaps are complete binary trees filled from left to right
		parent := (i - 1) / 2

		// if the parent is smaller than the child, we're done
		if mh.data[parent] <= mh.data[i] {
			break
		}

		// otherwise, swap the parent and child and continue bubbling up
		mh.data[parent], mh.data[i] = mh.data[i], mh.data[parent]
		i = parent
	}
}

func (h *MinHeap) down(i int) {
	n := len(h.data)
	for {
		// left and right are the indices of the left and right children of the element at index i
		left, right, smallest := 2*i+1, 2*i+2, i

		// if the left child exists and is smaller than the current smallest, update smallest
		if left < n && h.data[left] < h.data[smallest] {
			smallest = left
		}

		// if the right child exists and is smaller than the current smallest, update smallest
		if right < n && h.data[right] < h.data[smallest] {
			smallest = right
		}

		// if the smallest is still the current index, we're done
		if smallest == i {
			break
		}

		// otherwise, swap the current element with the smallest child and continue bubbling down
		h.data[i], h.data[smallest] = h.data[smallest], h.data[i]
		i = smallest
	}
}
