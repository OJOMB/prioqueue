package heaps

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMinHeapWithElementsAddedInConstructor(t *testing.T) {
	type testCase struct {
		name     string
		input    []int
		expected []int
	}

	testCases := []testCase{
		{
			name:     "basic test",
			input:    []int{5, 2, 8, 1},
			expected: []int{1, 2, 5, 8},
		},
		{
			name:     "all equal",
			input:    []int{3, 3, 3},
			expected: []int{3, 3, 3},
		},
		{
			name:     "empty",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "some negative",
			input:    []int{5, -2, 8, 1},
			expected: []int{-2, 1, 5, 8},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mh := NewMinHeap(tc.input...)

			var result = make([]int, 0, len(tc.input))
			for {
				val, ok := mh.Pop()
				if !ok {
					break
				}
				result = append(result, val)
			}

			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestMinHeapWithElementsAddedViaPush(t *testing.T) {
	type testCase struct {
		name     string
		input    []int
		expected []int
	}

	testCases := []testCase{
		{
			name:     "basic test",
			input:    []int{5, 2, 8, 1},
			expected: []int{8, 5, 2, 1},
		},
		{
			name:     "all equal",
			input:    []int{3, 3, 3},
			expected: []int{3, 3, 3},
		},
		{
			name:     "empty",
			input:    []int{},
			expected: []int{},
		},
		{
			name:     "some negative",
			input:    []int{5, -2, 8, 1},
			expected: []int{8, 5, 1, -2},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			mh := NewMinHeap()
			for _, v := range tc.input {
				mh.Push(v)
			}

			var result = make([]int, 0, len(tc.input))
			for {
				val, ok := mh.Pop()
				if !ok {
					break
				}
				result = append(result, val)
			}

			assert.Equal(t, tc.expected, result)
		})
	}
}
