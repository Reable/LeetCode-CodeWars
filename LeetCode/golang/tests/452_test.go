package tests

import (
	"golang/tasks"
	"testing"
)

func TestFindMinArrowShots452(t *testing.T) {
	tests := []struct {
		name   string
		points [][]int
		want   int
	}{
		{
			name:   "empty input",
			points: [][]int{},
			want:   0,
		},
		{
			name:   "single balloon",
			points: [][]int{{1, 5}},
			want:   1,
		},
		{
			name: "all balloons overlap",
			points: [][]int{
				{1, 6},
				{2, 5},
				{3, 7},
			},
			want: 1,
		},
		{
			name: "no balloons overlap",
			points: [][]int{
				{1, 2},
				{3, 4},
				{5, 6},
			},
			want: 3,
		},
		{
			name: "some balloons overlap",
			points: [][]int{
				{1, 4},
				{2, 5},
				{6, 8},
			},
			want: 2,
		},
		{
			name: "touching endpoints",
			points: [][]int{
				{1, 3},
				{3, 5},
			},
			want: 1,
		},
		{
			name: "same intervals",
			points: [][]int{
				{1, 5},
				{1, 5},
				{1, 5},
			},
			want: 1,
		},
		{
			name: "nested intervals",
			points: [][]int{
				{1, 10},
				{2, 8},
				{3, 7},
				{4, 6},
			},
			want: 1,
		},
		{
			name: "unsorted intervals",
			points: [][]int{
				{10, 16},
				{2, 8},
				{1, 6},
				{7, 12},
			},
			want: 2,
		},
		{
			name: "negative coordinates",
			points: [][]int{
				{-10, -5},
				{-8, -3},
				{0, 3},
				{2, 6},
			},
			want: 2,
		},
		{
			name: "same end points",
			points: [][]int{
				{1, 5},
				{2, 5},
				{3, 5},
			},
			want: 1,
		},
		{
			name: "multiple separate groups",
			points: [][]int{
				{1, 3},
				{2, 4},
				{5, 7},
				{6, 8},
				{9, 11},
			},
			want: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.FindMinArrowShots452(tt.points)

			if got != tt.want {
				t.Errorf("FindMinArrowShots452() = %d, want %d", got, tt.want)
			}
		})
	}
}
