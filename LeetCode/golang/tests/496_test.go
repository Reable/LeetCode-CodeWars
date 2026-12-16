package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestNextGreaterElement496(t *testing.T) {
	tests := []struct {
		name  string
		nums1 []int
		nums2 []int
		want  []int
	}{
		{
			name:  "Example 1",
			nums1: []int{4, 1, 2},
			nums2: []int{1, 3, 4, 2},
			want:  []int{-1, 3, -1},
		},
		{
			name:  "Example 2",
			nums1: []int{2, 4},
			nums2: []int{1, 2, 3, 4},
			want:  []int{3, -1},
		},
		{
			name:  "All elements have greater element",
			nums1: []int{1, 2},
			nums2: []int{1, 2, 3},
			want:  []int{2, 3},
		},
		{
			name:  "No greater elements",
			nums1: []int{3, 2, 1},
			nums2: []int{3, 2, 1},
			want:  []int{-1, -1, -1},
		},
		{
			name:  "Single element",
			nums1: []int{1},
			nums2: []int{1},
			want:  []int{-1},
		},
		{
			name:  "Greater element is not adjacent",
			nums1: []int{2},
			nums2: []int{2, 1, 3},
			want:  []int{3},
		},
		{
			name:  "Empty nums1",
			nums1: []int{},
			nums2: []int{1, 2, 3},
			want:  []int{},
		},
		{
			name:  "Empty nums2",
			nums1: []int{},
			nums2: []int{},
			want:  []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.NextGreaterElement496(tt.nums1, tt.nums2)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NextGreaterElement496(%v, %v) = %v, want %v",
					tt.nums1, tt.nums2, got, tt.want)
			}
		})
	}
}
