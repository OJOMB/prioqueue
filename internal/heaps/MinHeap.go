package heaps

type MinHeap struct {
	data []int
}

func NewMinHeap(is ...int) *MinHeap {
	data := make([]int, len(is))
	copy(data, is)

	// heapify the data slice to satisfy the min-heap property
	for i := len(data)/2 - 1; i >= 0; i-- {
		mh := &MinHeap{data: data}
		mh.down(i)
	}

	return &MinHeap{data: data}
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
	// IMPORTANT: we don't just replace the root with any element, we move the last element to the top and bubble it down to restore the heap property of the slice
	// swap-with-last is the only removal move that keeps the array a valid complete-tree shape,
	// and down(0) is specifically shaped to repair that particular kind of damage (one bad node at the root) in log n time.
	// Any other choice of "what goes in the vacated slot" either breaks completeness (i.e. something like slicing the front - mh.data = mh.data[1:])
	// or requires touching more than one path in the tree (which would cost more than O(log n) to fix).
	mh.data[0] = mh.data[last]
	// shrink the slice to remove the last element
	mh.data = mh.data[:last]

	// bubble down the new top element to restore the heap property
	mh.down(0)

	return top, true
}

// up bubbles a newly-inserted element toward the root until it's no longer smaller than its parent.
func (mh *MinHeap) up(i int) {
	// if i is 0 we have no need to bubble up, we're at the root
	for i > 0 {
		// parentIdx is the index of the parent of the element at i
		// this works because heaps are complete binary trees filled from left to right
		parentIdx := (i - 1) / 2

		// if the parent is smaller than the child, we're done
		if mh.data[parentIdx] <= mh.data[i] {
			break
		}

		// otherwise, swap the parent and child and continue bubbling up
		mh.data[parentIdx], mh.data[i] = mh.data[i], mh.data[parentIdx]
		i = parentIdx
	}
}

func (mh *MinHeap) down(i int) {
	n := len(mh.data)
	if n <= 1 {
		return
	}

	for {
		// left and right are the indices of the left and right children of the element at index i
		left, right, smallest := 2*i+1, 2*i+2, i

		// if the left child exists and is smaller than the current smallest, update smallest
		if left < n && mh.data[left] < mh.data[smallest] {
			smallest = left
		}

		// if the right child exists and is smaller than the current smallest, update smallest
		if right < n && mh.data[right] < mh.data[smallest] {
			smallest = right
		}

		// if the smallest is still the current index, we're done
		if smallest == i {
			break
		}

		// otherwise, swap the current element with the smallest child and continue bubbling down
		mh.data[i], mh.data[smallest] = mh.data[smallest], mh.data[i]
		i = smallest
	}
}
