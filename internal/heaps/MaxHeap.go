package heaps

type MaxHeap struct {
	data []int
}

func NewMaxHeap(is ...int) *MaxHeap {
	mh := &MaxHeap{data: is}
	// heapify the data slice to satisfy the max-heap property
	for i := len(is)/2 - 1; i >= 0; i-- {
		mh.down(i)
	}

	return mh
}

func (mh *MaxHeap) Push(i int) {
	mh.data = append(mh.data, i)
	mh.up(len(mh.data) - 1)
}

// Pop. WHEN YOU POP YOU GET THE TOP AND YOU JUST CAN'T STOP!
func (mh *MaxHeap) Pop() (int, bool) {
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

// up bubbles a newly-inserted element toward the root until it's no longer larger than its parent.
func (mh *MaxHeap) up(idx int) {
	// if i is 0 we have no need to bubble up, we're at the root
	for idx > 0 {
		// parentIdx is the index of the parent of the element at i
		// this works because heaps are complete binary trees filled from left to right
		// so we know that any children if they exist will be at 2*i+1 and 2*i+2, and the parent of any child will be at (i-1)/2
		parentIdx := (idx - 1) / 2

		// if the parent is smaller than the child, we're done
		// if the parent is larger than the child, we're done
		if mh.data[parentIdx] >= mh.data[idx] {
			break
		}

		// otherwise, swap the parent and child and continue bubbling up
		mh.data[parentIdx], mh.data[idx] = mh.data[idx], mh.data[parentIdx]
		idx = parentIdx
	}
}

func (mh *MaxHeap) down(i int) {
	heapLen := len(mh.data)
	if heapLen <= 1 {
		return
	}

	for {
		// leftChildIdx and rightChildIdx are the indices of the leftChildIdx and rightChildIdx children of the element at index i
		parentIdx, leftChildIdx, rightChildIdx := i, 2*i+1, 2*i+2

		// should we not check that the children

		// if the left child exists and is larger than the current largest, update largest
		if leftChildIdx < heapLen && mh.data[leftChildIdx] > mh.data[parentIdx] {
			parentIdx = leftChildIdx
		}

		// if the right child exists and is larger than the current largest, update largest
		if rightChildIdx < heapLen && mh.data[rightChildIdx] > mh.data[parentIdx] {
			parentIdx = rightChildIdx
		}

		// if the largest is still the current index, we're done
		if parentIdx == i {
			break
		}

		// otherwise, swap the current element with the largest child and continue bubbling down
		mh.data[i], mh.data[parentIdx] = mh.data[parentIdx], mh.data[i]
		i = parentIdx
	}
}
