package tasks

import (
	"sort"
)

func CountPairs2824(nums []int, target int) int {
	sort.Ints(nums)

	result := 0
	l, r := 0, len(nums)-1

	for l < r {
		sum := nums[l] + nums[r]

		if sum < target {
			result += r - l
			l++
		} else {
			r--
		}
	}

	return result
}
