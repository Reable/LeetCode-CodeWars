package tasks

func Insert57(intervals [][]int, newInterval []int) [][]int {
	result := [][]int{}
	uppend := true

	for i := range intervals {
		current := intervals[i]
		if current[1] < newInterval[0] {
			result = append(result, current)
			continue
		}

		if current[0] > newInterval[1] {
			uppend = false
			result = append(result, newInterval)

			result = append(result, intervals[i:]...)

			break
		}

		if isOverlapping57(current, newInterval) {
			newInterval = mergeTwo57(current, newInterval)
		}

	}

	if uppend {
		result = append(result, newInterval)
	}

	return result
}

func isOverlapping57(inv1, inv2 []int) bool {
	return max(inv1[0], inv2[0]) <= min(inv1[1], inv2[1])
}

func mergeTwo57(i1, i2 []int) []int {
	return []int{
		min(i1[0], i2[0]),
		max(i1[1], i2[1]),
	}
}
