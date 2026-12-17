package tasks

import (
	"unicode"
)

func CamelMatch1023(queries []string, pattern string) []bool {
	result := make([]bool, 0, len(queries))
	var patternPoint int

	for i := range queries {
		patternPoint = 0
		str := queries[i]

		for j := range str {
			symbol := str[j]
			if patternPoint < len(pattern) {
				if unicode.IsUpper(rune(symbol)) && str[j] != pattern[patternPoint] {
					patternPoint = -1
					break
				}

				if str[j] == pattern[patternPoint] {
					patternPoint++
				}
			} else if unicode.IsUpper(rune(symbol)) {
				patternPoint = -1
				break
			}
		}

		if patternPoint == len(pattern) {
			result = append(result, true)
		} else {
			result = append(result, false)
		}
	}
	return result
}
