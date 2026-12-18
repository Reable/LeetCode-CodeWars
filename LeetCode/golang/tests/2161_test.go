package tests

import (
	"golang/tasks"
	"slices"
	"testing"
)

func TestPivotArray2161(t *testing.T) {
	tests := []struct {
		name  string
		nums  []int
		pivot int
		want  []int
	}{
		{
			name:  "LeetCode example 1",
			nums:  []int{9, 12, 5, 10, 14, 3, 10},
			pivot: 10,
			want:  []int{9, 5, 3, 10, 10, 12, 14},
		},
		{
			name:  "LeetCode example 2",
			nums:  []int{-3, 4, 3, 2},
			pivot: 2,
			want:  []int{-3, 2, 4, 3},
		},
		{
			name:  "All elements equal pivot",
			nums:  []int{5, 5, 5, 5},
			pivot: 5,
			want:  []int{5, 5, 5, 5},
		},
		{
			name:  "All elements less than pivot",
			nums:  []int{1, 2, 3, 4},
			pivot: 5,
			want:  []int{1, 2, 3, 4},
		},
		{
			name:  "All elements greater than pivot",
			nums:  []int{6, 7, 8, 9},
			pivot: 5,
			want:  []int{6, 7, 8, 9},
		},
		{
			name:  "Mixed elements with multiple pivots",
			nums:  []int{3, 5, 2, 5, 8, 1, 5},
			pivot: 5,
			want:  []int{3, 2, 1, 5, 5, 5, 8},
		},
		{
			name:  "Preserve relative order",
			nums:  []int{9, 1, 8, 2, 7, 3, 6},
			pivot: 5,
			want:  []int{1, 2, 3, 9, 8, 7, 6},
		},
		{
			name:  "Single element",
			nums:  []int{5},
			pivot: 5,
			want:  []int{5},
		},
		{
			name:  "Empty array",
			nums:  []int{},
			pivot: 5,
			want:  []int{},
		},
	}

	implementations := []struct {
		name string
		fn   func([]int, int) []int
	}{
		{"v1", tasks.PivotArray2161_v1},
		{"v2", tasks.PivotArray2161_v2},
	}

	for _, impl := range implementations {
		t.Run(impl.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					got := impl.fn(tt.nums, tt.pivot)

					if !slices.Equal(got, tt.want) {
						t.Errorf("got %v, want %v", got, tt.want)
					}
				})
			}
		})
	}
}
