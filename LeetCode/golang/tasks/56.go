package tasks

import (
	"sort"
)

func Merge56(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return intervals
	}

	sort.Slice(intervals, func(a, b int) bool {
		return intervals[a][0] < intervals[b][0]
	})

	result := [][]int{intervals[0]}

	for i := 1; i < len(intervals); i++ {
		last := result[len(result)-1]
		current := intervals[i]

		if isOverlapping56(result[len(result)-1], intervals[i]) {
			result[len(result)-1] = mergeTwo56(last, current)
		} else {
			result = append(result, current)
		}
	}

	return result
}

func isOverlapping56(a, b []int) bool {
	return b[0] <= a[1]
}

func mergeTwo56(a, b []int) []int {
	return []int{a[0], max(a[1], b[1])}
}
