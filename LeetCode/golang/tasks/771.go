package tasks

func NumJewelsInStones771(jewels string, stones string) int {
	seen := make(map[rune]struct{})

	for _, jewel := range jewels {
		seen[jewel] = struct{}{}
	}

	result := 0
	for _, stone := range stones {
		if _, ok := seen[stone]; ok {
			result++
		}
	}
	return result
}
