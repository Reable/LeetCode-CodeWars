package tests

import (
	"golang/tasks"
	"testing"
)

func TestMaximumCount(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{
			name: "Example 1",
			nums: []int{-2, -1, -1, 1, 2, 3},
			want: 3,
		},
		{
			name: "Example 2",
			nums: []int{-3, -2, -1, 0, 0, 1, 2},
			want: 3,
		},
		{
			name: "Example 3",
			nums: []int{5, 20, 66, 1314},
			want: 4,
		},
		{
			name: "All negative",
			nums: []int{-5, -4, -3, -2, -1},
			want: 5,
		},
		{
			name: "All positive",
			nums: []int{1, 2, 3, 4, 5},
			want: 5,
		},
		{
			name: "All zeros",
			nums: []int{0, 0, 0, 0},
			want: 0,
		},
		{
			name: "No zeros, more negatives",
			nums: []int{-5, -4, -3, 1, 2},
			want: 3,
		},
		{
			name: "No zeros, more positives",
			nums: []int{-2, 1, 2, 3, 4},
			want: 4,
		},
		{
			name: "Single negative",
			nums: []int{-1},
			want: 1,
		},
		{
			name: "Single positive",
			nums: []int{1},
			want: 1,
		},
		{
			name: "Single zero",
			nums: []int{0},
			want: 0,
		},
		{
			name: "Empty array",
			nums: []int{},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.MaximumCount2529(tt.nums)

			if got != tt.want {
				t.Errorf("maximumCount(%v) = %d, want %d",
					tt.nums, got, tt.want)
			}
		})
	}
}
