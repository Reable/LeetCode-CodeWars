package tasks

import (
	"sort"
)

func FindMinArrowShots452(points [][]int) int {
	if len(points) <= 1 {
		return len(points)
	}

	sort.Slice(points, func(i, j int) bool {
		return points[i][1] < points[j][1]
	})

	res := 1
	prev := points[0][1]

	for i := 1; i < len(points); i++ {
		if prev <= points[i][1] && prev >= points[i][0] {
			continue
		}
		res++
		prev = points[i][1]
	}

	return res
}
