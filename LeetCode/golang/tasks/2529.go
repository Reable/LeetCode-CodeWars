package tasks

func MaximumCount2529(nums []int) int {
	left, right := -1, -1

	l, r := 0, len(nums)-1
	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] == 0 {
			left = mid
			r = mid - 1
		} else if nums[mid] > 0 {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}

	l, r = 0, len(nums)-1
	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] == 0 {
			right = mid
			l = mid + 1
		} else if nums[mid] > 0 {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}

	countNegatives := 0
	countPositive := 0

	if left == -1 && right == -1 {
		countNegatives = r + 1
		countPositive = len(nums) - l
	} else {
		countZeros := right - left + 1
		countNegatives = 0 + left
		countPositive = len(nums) - countNegatives - countZeros
	}

	return max(countNegatives, countPositive)
}
