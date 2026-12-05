package tasks

import (
	"sort"
)

func EraseOverlapIntervals435(intervals [][]int) int {
	if len(intervals) <= 1 {
		return 0
	}
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	temp := make([][]int, 0, len(intervals))
	temp = append(temp, intervals[0])

	result := 0

	for i := 1; i < len(intervals); i++ {
		curr := intervals[i]
		last := temp[len(temp)-1]

		if isOverlapping435(curr, last) {
			if curr[1] < last[1] {
				temp[len(temp)-1] = curr
			}
			result++
		} else {
			temp = append(temp, curr)
		}
	}

	if result > len(intervals) {
		return len(intervals) - result
	}

	return result
}

func isOverlapping435(i1, i2 []int) bool {
	return max(i1[0], i2[0]) < min(i1[1], i2[1])
}
