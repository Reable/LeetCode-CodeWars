package tasks

func FirstMatchingIndex3884(s string) int {
	l := 0
	r := len(s) - 1

	for l <= r {
		if s[l] == s[r] {
			return l
		}
		l++
		r--
	}

	return -1
}
