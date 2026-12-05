package tests

import (
	"golang/tasks"
	"testing"
)

func TestEraseOverlapIntervals(t *testing.T) {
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
			intervals: [][]int{{1, 2}},
			want:      0,
		},
		{
			name:      "no overlaps",
			intervals: [][]int{{1, 2}, {3, 4}, {5, 6}},
			want:      0,
		},
		{
			name:      "all intervals overlap",
			intervals: [][]int{{1, 4}, {2, 5}, {3, 6}},
			want:      2,
		},
		{
			name:      "nested intervals",
			intervals: [][]int{{1, 10}, {2, 3}, {4, 5}},
			want:      1,
		},
		{
			name:      "touching endpoints are not overlapping",
			intervals: [][]int{{1, 2}, {2, 3}, {3, 4}},
			want:      0,
		},
		{
			name:      "unsorted intervals",
			intervals: [][]int{{3, 4}, {1, 2}, {2, 3}},
			want:      0,
		},
		{
			name:      "same start",
			intervals: [][]int{{1, 3}, {1, 2}, {1, 4}},
			want:      2,
		},
		{
			name:      "same end",
			intervals: [][]int{{1, 3}, {2, 3}, {0, 3}},
			want:      2,
		},
		{
			name:      "negative values",
			intervals: [][]int{{-10, -5}, {-8, -3}, {-2, 0}},
			want:      1,
		},
		{
			name:      "long interval with smaller intervals inside",
			intervals: [][]int{{1, 100}, {2, 3}, {4, 5}, {6, 7}},
			want:      1,
		},
		{
			name:      "duplicate intervals",
			intervals: [][]int{{1, 3}, {1, 3}, {1, 3}},
			want:      2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.EraseOverlapIntervals435(tt.intervals)

			if got != tt.want {
				t.Errorf("eraseOverlapIntervals() = %d, want %d", got, tt.want)
			}
		})
	}
}
