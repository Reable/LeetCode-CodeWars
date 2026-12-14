package tasks

import (
	"math"
	"slices"
)

func NumOfUnplacedFruits3477(fruits []int, baskets []int) int {
	result := 0

	for _, b := range fruits {
		elem := findLeft3477(baskets, b)

		if elem != -1 {
			baskets[elem] = math.MinInt
		} else {
			result++
		}
	}

	return result
}

func findLeft3477(baskets []int, num int) int {
	idx := -1

	for i, basket := range slices.Backward(baskets) {
		if basket >= num {
			idx = i
		}
	}

	return idx
}
