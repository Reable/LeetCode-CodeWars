package tasks

import (
	"strconv"
)

func DigitFrequencyScore3945(n int) int {
	result := 0
	var seen [10]int

	for _, num := range strconv.Itoa(n) {
		if num < '0' || num > '9' {
			continue
		}
		numInt := int(num - '0')
		seen[numInt]++
	}

	for num, count := range seen {
		result += num * count
	}

	return result
}
