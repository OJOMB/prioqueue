package queue

import (
	"container/heap"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIntHeapMin(t *testing.T) {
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
		{
			name:     "example from main",
			input:    []int{5, 2, 8, 1, 3, 16, 2},
			expected: []int{1, 2, 2, 3, 5, 8, 16},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ih := NewIntHeapMin()
			for _, v := range tc.input {
				heap.Push(ih, v)
			}

			var result = make([]int, 0, len(tc.input))
			for ih.Len() > 0 {
				result = append(result, heap.Pop(ih).(int))
			}

			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestIntHeapMax(t *testing.T) {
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
		{
			name:     "example from main",
			input:    []int{5, 2, 8, 1, 3, 16, 2},
			expected: []int{16, 8, 5, 3, 2, 2, 1},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ih := NewIntHeapMax()
			for _, v := range tc.input {
				heap.Push(ih, v)
			}

			var result = make([]int, 0, len(tc.input))
			for ih.Len() > 0 {
				result = append(result, heap.Pop(ih).(int))
			}

			assert.Equal(t, tc.expected, result)
		})
	}
}
