package tasks

import "sort"

func RemoveCoveredIntervals1288(intervals [][]int) int {
	result := len(intervals)

	if result == 0 {
		return result
	}

	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i][0] == intervals[j][0] {
			return intervals[i][1] > intervals[j][1]
		}
		return intervals[i][0] < intervals[j][0]
	})

	maxEnd := intervals[0][1]

	for i := 1; i < len(intervals); i++ {
		if intervals[i][1] <= maxEnd {
			result--
		} else {
			maxEnd = intervals[i][1]
		}
	}

	return result
}
