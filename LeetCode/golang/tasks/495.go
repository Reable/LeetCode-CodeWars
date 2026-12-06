package tasks

func FindPoisonedDuration495(timeSeries []int, duration int) int {
	if len(timeSeries) < 1 {
		return 0
	}

	result := duration

	for i := 1; i < len(timeSeries); i++ {
		prevStart := timeSeries[i-1]
		current := timeSeries[i]

		result += min(duration, current-prevStart)
	}

	return result
}

// 1 3     5
// 1- 1,5
// 2- 3,8
