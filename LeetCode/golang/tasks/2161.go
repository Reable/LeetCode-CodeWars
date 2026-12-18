package tasks

import (
	"slices"
)

func PivotArray2161_v1(nums []int, pivot int) []int {
	left := make([]int, 0)
	right := make([]int, 0)

	countPivot := 0

	for i := range nums {
		if nums[i] == pivot {
			countPivot++
		} else if nums[i] < pivot {
			left = append(left, nums[i])
		} else {
			right = append(right, nums[i])
		}
	}
	center := make([]int, 0, countPivot)
	for range countPivot {
		center = append(center, pivot)
	}

	return slices.Concat(left, center, right)
}

func PivotArray2161_v2(nums []int, pivot int) []int {
	result := make([]int, len(nums))

	l, r := 0, len(nums)-1

	for i := range nums {
		if nums[i] < pivot {
			result[l] = nums[i]
			l++
		}

		if nums[len(nums)-1-i] > pivot {
			result[r] = nums[len(nums)-1-i]
			r--
		}
	}

	for i := l; i <= r; i++ {
		result[i] = pivot
	}

	return result
}
