package tasks

import "unsafe"

func ReversePrefix3794(s string, k int) string {
	result := []byte(s)

	l, r := 0, k-1

	for l < r {
		result[l], result[r] = result[r], result[l]
		l++
		r--
	}

	return unsafe.String(unsafe.SliceData(result), len(result))
}
