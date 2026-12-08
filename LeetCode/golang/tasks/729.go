package tasks

import (
	"sort"
)

type MyCalendar729 struct {
	BookTime [][]int
}

func Constructor729() MyCalendar729 {
	return MyCalendar729{
		BookTime: make([][]int, 0),
	}
}

func (this *MyCalendar729) Book729(startTime int, endTime int) bool {
	if !this.checkOverlapping729(startTime, endTime) {
		return false
	}

	this.BookTime = append(this.BookTime, []int{startTime, endTime})
	sort.Slice(this.BookTime, func(i, j int) bool {
		return this.BookTime[i][0] < this.BookTime[j][0]
	})

	return true
}

func (this *MyCalendar729) checkOverlapping729(start, end int) bool {
	for i := 0; i < len(this.BookTime); i++ {
		curr := this.BookTime[i]

		if start < curr[1] && curr[0] < end {
			return false
		}

		if curr[0] >= end {
			break
		}
	}
	return true
}

/**
 * Your MyCalendar object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Book(startTime,endTime);
 */
