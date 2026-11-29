package tests

import (
	"golang/tasks"
	"slices"
	"sort"
	"testing"
)

func TestFindDisappearedNumbers448(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{
			name: "example 1",
			nums: []int{4, 3, 2, 7, 8, 2, 3, 1},
			want: []int{5, 6},
		},
		{
			name: "example 2",
			nums: []int{1, 1},
			want: []int{2},
		},
		{
			name: "no missing numbers",
			nums: []int{1, 2, 3, 4, 5},
			want: []int{},
		},
		{
			name: "only one unique number",
			nums: []int{2, 2, 2, 2},
			want: []int{1, 3, 4},
		},
		{
			name: "all numbers duplicated",
			nums: []int{1, 1, 2, 2, 3, 3},
			want: []int{4, 5, 6},
		},
		{
			name: "empty input",
			nums: []int{},
			want: []int{},
		},
		{
			name: "single element",
			nums: []int{1},
			want: []int{},
		},
	}

	implementations := []struct {
		name string
		fn   func([]int) []int
	}{
		{
			name: "v1",
			fn:   tasks.FindDisappearedNumbers448_v1,
		},
		{
			name: "v2",
			fn:   tasks.FindDisappearedNumbers448_v2,
		},
	}

	for _, impl := range implementations {
		t.Run(impl.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					// Copy input to avoid modifying the original test data.
					nums := slices.Clone(tt.nums)

					got := impl.fn(nums)

					// v1 uses a map, so sort before comparison.
					sort.Ints(got)

					if !slices.Equal(got, tt.want) {
						t.Errorf(
							"got %v, want %v",
							got,
							tt.want,
						)
					}
				})
			}
		})
	}
}
