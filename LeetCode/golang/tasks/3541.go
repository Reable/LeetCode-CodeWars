package tasks

func MaxFreqSum3541(s string) int {
	temp := make(map[rune]int)

	maxV := 0
	maxC := 0

	for _, v := range s {
		temp[v]++

		if v == 'a' || v == 'e' || v == 'i' || v == 'o' || v == 'u' {
			if temp[v] > maxV {
				maxV = temp[v]
			}
		} else {
			if temp[v] > maxC {
				maxC = temp[v]
			}
		}
	}

	return maxV + maxC
}
