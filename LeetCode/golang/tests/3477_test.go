package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestNumOfUnplacedFruits(t *testing.T) {
	tests := []struct {
		name    string
		fruits  []int
		baskets []int
		want    int
	}{
		{
			name:    "Example 1",
			fruits:  []int{4, 2, 5},
			baskets: []int{3, 5, 4},
			want:    1,
		},
		{
			name:    "All fruits placed",
			fruits:  []int{1, 2, 3},
			baskets: []int{3, 2, 1},
			want:    1,
		},
		{
			name:    "No fruits placed",
			fruits:  []int{5, 6, 7},
			baskets: []int{1, 2, 3},
			want:    3,
		},
		{
			name:    "Only one basket",
			fruits:  []int{2, 1, 3},
			baskets: []int{2, 2, 2},
			want:    1,
		},
		{
			name:    "Exact capacity match",
			fruits:  []int{5, 3, 2},
			baskets: []int{5, 3, 2},
			want:    0,
		},
		{
			name:    "Leftmost basket must be selected",
			fruits:  []int{4, 2},
			baskets: []int{5, 4},
			want:    0,
		},
		{
			name:    "Repeated fruit quantities",
			fruits:  []int{3, 3, 3},
			baskets: []int{3, 3, 3},
			want:    0,
		},
		{
			name:    "Repeated basket capacities",
			fruits:  []int{4, 4, 4},
			baskets: []int{5, 5, 5},
			want:    0,
		},
		{
			name:    "One fruit and multiple baskets",
			fruits:  []int{4},
			baskets: []int{2, 3, 5},
			want:    0,
		},
		{
			name:    "One fruit cannot fit",
			fruits:  []int{10},
			baskets: []int{2, 3, 5},
			want:    1,
		},
		{
			name:    "All baskets used early",
			fruits:  []int{1, 1, 1, 1},
			baskets: []int{1, 1, 1, 1},
			want:    0,
		},
		{
			name:    "Mixed placement",
			fruits:  []int{6, 4, 8, 2},
			baskets: []int{5, 8, 3, 6},
			want:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.NumOfUnplacedFruits3477(
				tt.fruits,
				tt.baskets,
			)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}
