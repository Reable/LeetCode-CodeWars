package tasks

func FindErrorNums645(nums []int) []int {
	duplicate := 0
	missing := 0
	seen := make([]bool, len(nums))

	for _, num := range nums {
		if seen[num-1] {
			duplicate = num
		}
		seen[num-1] = true
	}

	for i, exists := range seen {
		if !exists {
			missing = i + 1
			break
		}
	}

	return []int{duplicate, missing}
}
