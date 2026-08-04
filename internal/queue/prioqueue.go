package queue

import "container/heap"

// intFlatStore is a min-heap of ints implemented using the idiomatic approach of satisfying the heap.Interface
type intFlatStore []int

type IntHeapMin struct {
	*intFlatStore
}

type IntHeapMax struct {
	*intFlatStore
}

func NewIntHeapMin(is ...int) *IntHeapMin {
	if len(is) == 0 {
		return &IntHeapMin{&intFlatStore{}}
	}

	ih := intFlatStore(is)

	heap.Init(&ih) // arrange into heap order
	return &IntHeapMin{&ih}
}

func NewIntHeapMax(is ...int) *IntHeapMax {
	if len(is) == 0 {
		return &IntHeapMax{&intFlatStore{}}
	}

	ih := intFlatStore(is)

	heap.Init(&ih) // arrange into heap order
	return &IntHeapMax{&ih}
}

// first satisfy the sort.Interface
// type Interface interface {
// 	Len() int
// 	Less(i, j int) bool
// 	Swap(i, j int)
// }

// NB we define these methods on IntHeap.
// Go's rule: the method set of *T includes all methods declared with receiver T,
// plus all methods declared with receiver *T. It only goes one direction — T's method set does not include *T methods.
// this is why *IntHeap will fully implement heap.Interface despite sort.Interface methods being defined on IntHeap

// Len returns the length of the IntHeap
func (ih intFlatStore) Len() int {
	return len(ih)
}

// Less reports whether the element with index i must sort before the element with index j.
//
// If both Less(i, j) and Less(j, i) are false,
// then the elements at index i and j are considered equal.
// Sort may place equal elements in any order in the final result,
// while Stable preserves the original input order of equal elements.
//
// Less must describe a [Strict Weak Ordering]. For example:
//   - if both Less(i, j) and Less(j, k) are true, then Less(i, k) must be true as well.
//   - if both Less(i, j) and Less(j, k) are false, then Less(i, k) must be false as well.
func (ih intFlatStore) Less(i, j int) bool {
	return ih[i] < ih[j]
}

// Shadows the promoted Less from IntHeap — everything else (Len, Swap, Push, Pop)
// is still promoted straight through to the embedded IntHeap.
func (mih *IntHeapMax) Less(i, j int) bool {
	return (*mih.intFlatStore)[i] > (*mih.intFlatStore)[j]
}

func (ih intFlatStore) Swap(i, j int) {
	ih[i], ih[j] = ih[j], ih[i]
}

// now implement the rest of the heap.Interface
// type Interface interface {
// 	sort.Interface
// 	Push(x any) // add x as element Len()
// 	Pop() any   // remove and return element Len() - 1.
// }

// Push adds x to the end of the IntHeap slice
func (ih *intFlatStore) Push(x any) {
	xInt, ok := x.(int)
	if !ok {
		return
	}

	*ih = append(*ih, xInt)
}

// Pop removes and returns the last element of the IntHeap
// will panic if an attempt is made to Pop an empty IntHeap
func (ih *intFlatStore) Pop() any {
	h := *ih
	i := h[len(h)-1]

	*ih = h[:len(h)-1]

	return i
}
