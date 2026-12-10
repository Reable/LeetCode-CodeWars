package tasks

func ArrangeCoins441(n int) int {
	l, r := 0, n

	for l <= r {
		mid := l + (r-l)/2

		coins := int64(mid) * int64(mid+1) / 2

		if coins == int64(n) {
			return mid
		}

		if coins > int64(n) {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}

	return r
}
