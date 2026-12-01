package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestFindErrorNums645(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{
			name: "basic example",
			nums: []int{1, 2, 2, 4},
			want: []int{2, 3},
		},
		{
			name: "duplicate at beginning",
			nums: []int{1, 1},
			want: []int{1, 2},
		},
		{
			name: "duplicate at end",
			nums: []int{1, 2, 3, 3},
			want: []int{3, 4},
		},
		{
			name: "missing first number",
			nums: []int{2, 2},
			want: []int{2, 1},
		},
		{
			name: "missing last number",
			nums: []int{1, 1},
			want: []int{1, 2},
		},
		{
			name: "larger example",
			nums: []int{3, 2, 3, 4, 6, 5},
			want: []int{3, 1},
		},
		{
			name: "duplicate in middle",
			nums: []int{1, 3, 3},
			want: []int{3, 2},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.FindErrorNums645(tt.nums)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("FindErrorNums645(%v) = %v; want %v",
					tt.nums, got, tt.want)
			}
		})
	}
}
