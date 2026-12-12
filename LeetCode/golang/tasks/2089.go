package tasks

import (
	"fmt"
	"sort"
)

func TargetIndices2089(nums []int, target int) []int {
	res := make([]int, 0)

	sort.Ints(nums)
	fmt.Println(nums)

	l := 0
	r := len(nums) - 1

	left := -1
	right := -1

	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] == target {
			left = mid
			r = mid - 1
		} else if nums[mid] > target {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}

	l = 0
	r = len(nums) - 1

	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] == target {
			right = mid
			l = mid + 1
		} else if nums[mid] > target {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}

	if left == -1 {
		return res
	}

	for i := left; i <= right; i++ {
		res = append(res, i)
	}

	return res
}
