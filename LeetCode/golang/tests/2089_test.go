package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestTargetIndices2089(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   []int
	}{
		{
			name:   "Example 1",
			nums:   []int{1, 2, 5, 2, 3},
			target: 2,
			want:   []int{1, 2},
		},
		{
			name:   "Example 2",
			nums:   []int{1, 2, 5, 2, 3},
			target: 3,
			want:   []int{3},
		},
		{
			name:   "Example 3",
			nums:   []int{1, 2, 5, 2, 3},
			target: 5,
			want:   []int{4},
		},
		{
			name:   "Target not found",
			nums:   []int{1, 2, 3, 4, 5},
			target: 6,
			want:   []int{},
		},
		{
			name:   "All elements equal",
			nums:   []int{2, 2, 2, 2},
			target: 2,
			want:   []int{0, 1, 2, 3},
		},
		{
			name:   "Single element found",
			nums:   []int{5},
			target: 5,
			want:   []int{0},
		},
		{
			name:   "Single element not found",
			nums:   []int{5},
			target: 2,
			want:   []int{},
		},
		{
			name:   "Empty array",
			nums:   []int{},
			target: 2,
			want:   []int{},
		},
		{
			name:   "Duplicates at the beginning",
			nums:   []int{2, 2, 2, 3, 4, 5},
			target: 2,
			want:   []int{0, 1, 2},
		},
		{
			name:   "Duplicates at the end",
			nums:   []int{1, 2, 3, 5, 5, 5},
			target: 5,
			want:   []int{3, 4, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.TargetIndices2089(tt.nums, tt.target)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TargetIndices2089() = %v, want %v", got, tt.want)
			}
		})
	}
}
