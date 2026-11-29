package tasks

func FindDisappearedNumbers448_v1(nums []int) []int {
	var result []int

	temp := make(map[int]int)
	for i := 1; i <= len(nums); i++ {
		temp[i] = 0
	}
	for _, num := range nums {
		temp[num]++
	}

	for num, count := range temp {
		if count == 0 {
			result = append(result, num)
		}
	}

	return result
}

func FindDisappearedNumbers448_v2(nums []int) []int {
	var result []int
	bitMap := make([]int, len(nums))
	for _, num := range nums {
		bitMap[num-1]++
	}

	for i, count := range bitMap {
		if count == 0 {
			result = append(result, i+1)
		}
	}

	return result
}
