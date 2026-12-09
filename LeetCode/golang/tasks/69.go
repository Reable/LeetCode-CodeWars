package tasks

func MySqrt69(x int) int {
	if x <= 1 {
		return x
	}

	l, r := 1, x

	for r-l > 1 {
		mid := l + (r-l)/2

		if mid <= x/mid {
			l = mid
		} else {
			r = mid
		}
	}
	return l
}
