package tests

import (
	"golang/tasks"
	"testing"
)

func TestRemoveCoveredIntervals1288(t *testing.T) {
	tests := []struct {
		name      string
		intervals [][]int
		want      int
	}{
		{
			name:      "empty intervals",
			intervals: [][]int{},
			want:      0,
		},
		{
			name:      "single interval",
			intervals: [][]int{{1, 4}},
			want:      1,
		},
		{
			name:      "example 1",
			intervals: [][]int{{1, 4}, {3, 6}, {2, 8}},
			want:      2,
		},
		{
			name:      "example 2",
			intervals: [][]int{{1, 4}, {2, 3}},
			want:      1,
		},
		{
			name:      "no covered intervals",
			intervals: [][]int{{1, 2}, {3, 4}, {5, 6}},
			want:      3,
		},
		{
			name:      "all intervals covered",
			intervals: [][]int{{1, 10}, {2, 9}, {3, 8}, {4, 7}},
			want:      1,
		},
		{
			name:      "same start different end",
			intervals: [][]int{{1, 4}, {1, 10}},
			want:      1,
		},
		{
			name:      "same end different start",
			intervals: [][]int{{1, 5}, {2, 5}, {3, 5}},
			want:      1,
		},
		{
			name:      "duplicate intervals",
			intervals: [][]int{{1, 5}, {1, 5}, {1, 5}},
			want:      1,
		},
		{
			name:      "nested intervals",
			intervals: [][]int{{1, 100}, {2, 3}, {4, 5}, {6, 7}},
			want:      1,
		},
		{
			name:      "unsorted intervals",
			intervals: [][]int{{4, 6}, {1, 10}, {2, 5}, {12, 15}},
			want:      2,
		},
		{
			name:      "touching intervals",
			intervals: [][]int{{1, 3}, {3, 5}, {5, 7}},
			want:      3,
		},
		{
			name:      "partially overlapping but not covered",
			intervals: [][]int{{1, 5}, {3, 8}, {7, 10}},
			want:      3,
		},
		{
			name:      "negative values",
			intervals: [][]int{{-10, 10}, {-5, 5}, {0, 3}},
			want:      1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.RemoveCoveredIntervals1288(tt.intervals)

			if got != tt.want {
				t.Errorf(
					"RemoveCoveredIntervals1288(%v) = %d, want %d",
					tt.intervals,
					got,
					tt.want,
				)
			}
		})
	}
}
