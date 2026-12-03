package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestIntervalIntersection986(t *testing.T) {
	tests := []struct {
		name       string
		firstList  [][]int
		secondList [][]int
		expected   [][]int
	}{
		{
			name:       "both lists empty",
			firstList:  [][]int{},
			secondList: [][]int{},
			expected:   [][]int{},
		},
		{
			name:       "first list empty",
			firstList:  [][]int{},
			secondList: [][]int{{1, 3}, {5, 9}},
			expected:   [][]int{},
		},
		{
			name:       "second list empty",
			firstList:  [][]int{{1, 3}, {5, 9}},
			secondList: [][]int{},
			expected:   [][]int{},
		},
		{
			name:       "single intersection",
			firstList:  [][]int{{1, 5}},
			secondList: [][]int{{3, 7}},
			expected:   [][]int{{3, 5}},
		},
		{
			name:       "no intersections",
			firstList:  [][]int{{1, 2}, {5, 6}},
			secondList: [][]int{{3, 4}, {7, 8}},
			expected:   [][]int{},
		},
		{
			name:       "leetcode example",
			firstList:  [][]int{{0, 2}, {5, 10}, {13, 23}, {24, 25}},
			secondList: [][]int{{1, 5}, {8, 12}, {15, 24}, {25, 26}},
			expected: [][]int{
				{1, 2},
				{5, 5},
				{8, 10},
				{15, 23},
				{24, 24},
				{25, 25},
			},
		},
		{
			name:       "complete overlap",
			firstList:  [][]int{{1, 10}},
			secondList: [][]int{{2, 5}},
			expected:   [][]int{{2, 5}},
		},
		{
			name:       "touching endpoints",
			firstList:  [][]int{{1, 4}},
			secondList: [][]int{{4, 7}},
			expected:   [][]int{{4, 4}},
		},
		{
			name:       "multiple intersections",
			firstList:  [][]int{{1, 5}, {10, 15}},
			secondList: [][]int{{2, 3}, {4, 12}},
			expected:   [][]int{{2, 3}, {4, 5}, {10, 12}},
		},
		{
			name:       "first interval ends earlier",
			firstList:  [][]int{{1, 3}},
			secondList: [][]int{{2, 5}},
			expected:   [][]int{{2, 3}},
		},
		{
			name:       "second interval ends earlier",
			firstList:  [][]int{{2, 5}},
			secondList: [][]int{{1, 3}},
			expected:   [][]int{{2, 3}},
		},
		{
			name:       "negative numbers",
			firstList:  [][]int{{-10, -5}, {0, 5}},
			secondList: [][]int{{-7, -2}, {3, 8}},
			expected:   [][]int{{-7, -5}, {3, 5}},
		},
		{
			name:       "same intervals",
			firstList:  [][]int{{1, 3}, {5, 8}},
			secondList: [][]int{{1, 3}, {5, 8}},
			expected:   [][]int{{1, 3}, {5, 8}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.IntervalIntersection986(
				tt.firstList,
				tt.secondList,
			)

			if !reflect.DeepEqual(got, tt.expected) {
				t.Errorf(
					"IntervalIntersection986() = %v, want %v",
					got,
					tt.expected,
				)
			}
		})
	}
}
