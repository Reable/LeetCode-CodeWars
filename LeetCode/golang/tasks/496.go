package tasks

func NextGreaterElement496(nums1 []int, nums2 []int) []int {
	result := make([]int, 0, len(nums1))
	maxElem := -1

	temp := make(map[int]int)
	for i := range nums2 {
		temp[nums2[i]] = i
		if maxElem < nums2[i] {
			maxElem = nums2[i]
		}
	}

	for i := range nums1 {
		curr := nums1[i]
		if curr >= maxElem {
			result = append(result, -1)
			continue
		}

		checkFind := false
		currId := temp[curr]

		for j := currId + 1; j < len(nums2); j++ {
			if nums2[j] == curr {
				continue
			}

			if nums2[j] > curr {
				result = append(result, nums2[j])
				checkFind = true
				break
			}
		}
		if !checkFind {
			result = append(result, -1)
		}
	}

	return result
}
