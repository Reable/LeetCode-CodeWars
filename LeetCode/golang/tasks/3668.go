package tasks

func RecoverOrder3668(order []int, friends []int) []int {
	result := make([]int, 0)
	seen := make(map[int]struct{})

	for _, n := range friends {
		seen[n] = struct{}{}
	}

	for _, n := range order {
		if _, ok := seen[n]; ok {
			result = append(result, n)
		}
	}

	return result
}
