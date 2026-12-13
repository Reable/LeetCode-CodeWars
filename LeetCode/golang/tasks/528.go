package tasks

import (
	"math/rand"
)

type Solution528 struct {
	data   []int
	Prefix []int
	Total  int
}

func Constructor528(w []int) Solution528 {
	prefix := make([]int, 0, len(w))
	prefix = append(prefix, w[0])

	total := w[0]
	for i := 1; i < len(w); i++ {
		prefix = append(prefix, w[i]+prefix[i-1])
		total += w[i]
	}

	return Solution528{data: w, Prefix: prefix, Total: total}
}

func (this *Solution528) PickIndex528() int {
	target := rand.Intn(this.Total)

	l, r := 0, len(this.Prefix)-1

	for l < r {
		mid := l + (r-l)/2
		if this.Prefix[mid] > target {
			r = mid
		} else {
			l = mid + 1
		}
	}

	return l
}

//func (this *Solution) weightRandom() int {
//	total := 0
//
//	for _, num := range this.data {
//		total += num
//	}
//
//	r := rand.Intn(total)
//
//	for i, w := range this.data {
//		r -= w
//
//		if r < 0 {
//			return i
//		}
//	}
//
//	return -1
//}

/**
 * Your Solution object will be instantiated and called as such:
 * obj := Constructor(w);
 * param_1 := obj.PickIndex();
 */
