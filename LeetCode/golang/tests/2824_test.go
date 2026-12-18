package tests

import (
	"golang/tasks"
	"testing"
)

func TestCountPairs2824(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   int
	}{
		{
			name:   "LeetCode example 1",
			nums:   []int{-1, 1, 2, 3, 1},
			target: 2,
			want:   3,
		},
		{
			name:   "LeetCode example 2",
			nums:   []int{-6, 2, 5, -2, -7, -1, 3},
			target: -2,
			want:   10,
		},
		{
			name:   "All pairs are valid",
			nums:   []int{1, 2, 3, 4},
			target: 10,
			want:   6,
		},
		{
			name:   "No valid pairs",
			nums:   []int{5, 6, 7, 8},
			target: 5,
			want:   0,
		},
		{
			name:   "Duplicate elements",
			nums:   []int{1, 1, 1, 1},
			target: 3,
			want:   6,
		},
		{
			name:   "Negative numbers",
			nums:   []int{-5, -4, -3, -2},
			target: -5,
			want:   5,
		},
		{
			name:   "Mixed positive and negative",
			nums:   []int{-3, -1, 0, 2, 4},
			target: 2,
			want:   6,
		},
		{
			name:   "Single element",
			nums:   []int{1},
			target: 5,
			want:   0,
		},
		{
			name:   "Empty array",
			nums:   []int{},
			target: 5,
			want:   0,
		},
		{
			name:   "Exactly equal to target",
			nums:   []int{1, 2, 3, 4},
			target: 5,
			want:   2,
		},
		{
			name:   "Two equal elements",
			nums:   []int{2, 2},
			target: 5,
			want:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.CountPairs2824(tt.nums, tt.target)

			if got != tt.want {
				t.Errorf(
					"CountPairs2824(%v, %d) = %d, want %d",
					tt.nums, tt.target, got, tt.want,
				)
			}
		})
	}
}
