package tasks

func IsPerfectSquare367(num int) bool {
	temp := num

	l, r := 0, num

	for l <= r {
		mid := l + (r-l)/2

		square := mid * mid
		if square == temp {
			return true
		}

		if square < temp {
			l = mid + 1
		} else {
			r = mid - 1
		}

	}

	return false
}
