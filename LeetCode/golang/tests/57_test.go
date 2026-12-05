package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestInsert57(t *testing.T) {
	tests := []struct {
		name        string
		intervals   [][]int
		newInterval []int
		want        [][]int
	}{
		{
			name:        "empty intervals",
			intervals:   [][]int{},
			newInterval: []int{2, 5},
			want:        [][]int{{2, 5}},
		},
		{
			name:        "insert before all",
			intervals:   [][]int{{3, 5}, {7, 9}},
			newInterval: []int{1, 2},
			want:        [][]int{{1, 2}, {3, 5}, {7, 9}},
		},
		{
			name:        "insert after all",
			intervals:   [][]int{{1, 2}, {4, 5}},
			newInterval: []int{7, 9},
			want:        [][]int{{1, 2}, {4, 5}, {7, 9}},
		},
		{
			name:        "insert between intervals",
			intervals:   [][]int{{1, 2}, {6, 8}},
			newInterval: []int{3, 5},
			want:        [][]int{{1, 2}, {3, 5}, {6, 8}},
		},
		{
			name:        "overlap one interval",
			intervals:   [][]int{{1, 3}, {6, 9}},
			newInterval: []int{2, 5},
			want:        [][]int{{1, 5}, {6, 9}},
		},
		{
			name:        "overlap multiple intervals",
			intervals:   [][]int{{1, 2}, {3, 5}, {6, 7}, {8, 10}},
			newInterval: []int{4, 9},
			want:        [][]int{{1, 2}, {3, 10}},
		},
		{
			name:        "new interval contains all",
			intervals:   [][]int{{2, 3}, {5, 7}},
			newInterval: []int{1, 8},
			want:        [][]int{{1, 8}},
		},
		{
			name:        "new interval inside existing",
			intervals:   [][]int{{1, 10}},
			newInterval: []int{3, 5},
			want:        [][]int{{1, 10}},
		},
		{
			name:        "touching left endpoint",
			intervals:   [][]int{{3, 5}},
			newInterval: []int{1, 3},
			want:        [][]int{{1, 5}},
		},
		{
			name:        "touching right endpoint",
			intervals:   [][]int{{1, 3}},
			newInterval: []int{3, 5},
			want:        [][]int{{1, 5}},
		},
		{
			name:        "no overlap with negative values",
			intervals:   [][]int{{-10, -5}, {0, 3}},
			newInterval: []int{-4, -1},
			want:        [][]int{{-10, -5}, {-4, -1}, {0, 3}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.Insert57(tt.intervals, tt.newInterval)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Insert57() = %v, want %v", got, tt.want)
			}
		})
	}
}
