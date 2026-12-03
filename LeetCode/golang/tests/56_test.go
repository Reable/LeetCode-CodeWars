package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestMerge56(t *testing.T) {
	tests := []struct {
		name     string
		input    [][]int
		expected [][]int
	}{
		{
			name:     "empty intervals",
			input:    [][]int{},
			expected: [][]int{},
		},
		{
			name:     "single interval",
			input:    [][]int{{1, 3}},
			expected: [][]int{{1, 3}},
		},
		{
			name:     "no overlapping intervals",
			input:    [][]int{{1, 2}, {4, 5}, {7, 8}},
			expected: [][]int{{1, 2}, {4, 5}, {7, 8}},
		},
		{
			name:     "all intervals overlap",
			input:    [][]int{{1, 5}, {2, 6}, {3, 8}},
			expected: [][]int{{1, 8}},
		},
		{
			name:     "partially overlapping intervals",
			input:    [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}},
			expected: [][]int{{1, 6}, {8, 10}, {15, 18}},
		},
		{
			name:     "unsorted intervals",
			input:    [][]int{{8, 10}, {1, 3}, {15, 18}, {2, 6}},
			expected: [][]int{{1, 6}, {8, 10}, {15, 18}},
		},
		{
			name:     "nested intervals",
			input:    [][]int{{1, 10}, {2, 3}, {4, 5}, {6, 8}},
			expected: [][]int{{1, 10}},
		},
		{
			name:     "touching intervals",
			input:    [][]int{{1, 4}, {4, 5}},
			expected: [][]int{{1, 5}},
		},
		{
			name:     "chain of overlapping intervals",
			input:    [][]int{{1, 4}, {2, 5}, {4, 7}, {6, 9}},
			expected: [][]int{{1, 9}},
		},
		{
			name:     "same intervals",
			input:    [][]int{{1, 3}, {1, 3}, {1, 3}},
			expected: [][]int{{1, 3}},
		},
		{
			name:     "negative numbers",
			input:    [][]int{{-10, -5}, {-7, -2}, {0, 3}},
			expected: [][]int{{-10, -2}, {0, 3}},
		},
		{
			name:     "same start points",
			input:    [][]int{{1, 5}, {1, 3}, {1, 8}},
			expected: [][]int{{1, 8}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.Merge56(tt.input)

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf(
					"Merge56() = %v, want %v",
					got,
					tt.expected,
				)
			}
		})
	}
}
