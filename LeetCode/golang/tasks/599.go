package tasks

import (
	"math"
)

func FindRestaurant599(list1 []string, list2 []string) []string {
	results := []string{}

	count := map[string]int{}

	for i, str := range list1 {
		count[str] = i
	}

	minIdx := math.MaxInt
	for i, str := range list2 {
		_, ok := count[str]
		if !ok {
			continue
		}

		idx := count[str] + i
		if idx < minIdx {
			minIdx = idx
			results = []string{str}
		} else if idx == minIdx {
			results = append(results, str)
		}

	}

	return results
}
