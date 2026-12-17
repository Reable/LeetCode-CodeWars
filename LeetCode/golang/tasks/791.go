package tasks

func СustomSortString791(order string, s string) string {
	result := make([]byte, 0, len(s))

	temp := map[byte]int{}

	for i := range s {
		temp[s[i]]++
	}

	for i := range order {
		elem := order[i]
		count := temp[elem]
		for range count {
			result = append(result, elem)
			temp[order[i]]--
		}
	}

	for i := range temp {
		if temp[i] > 0 {
			count := temp[i]
			for range count {
				result = append(result, i)
				temp[i]--
			}
		}
	}

	return string(result)
}
