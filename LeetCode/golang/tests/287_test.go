package tests

import (
	"golang/tasks"
	"testing"
)

func TestFindDuplicate287(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{
			name: "example 1",
			nums: []int{1, 3, 4, 2, 2},
			want: 2,
		},
		{
			name: "example 2",
			nums: []int{3, 1, 3, 4, 2},
			want: 3,
		},
		{
			name: "duplicate appears multiple times",
			nums: []int{2, 2, 2, 2, 2},
			want: 2,
		},
		{
			name: "duplicate at the beginning",
			nums: []int{2, 2, 1, 3},
			want: 2,
		},
		{
			name: "duplicate at the end",
			nums: []int{1, 4, 3, 2, 4},
			want: 4,
		},
		{
			name: "long sequence",
			nums: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 15},
			want: 15,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.FindDuplicate287(tt.nums)

			if got != tt.want {
				t.Errorf("FindDuplicate287(%v) = %d, want %d",
					tt.nums, got, tt.want)
			}
		})
	}
}
