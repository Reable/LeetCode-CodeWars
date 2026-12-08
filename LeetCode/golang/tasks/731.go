package tasks

type MyCalendarTwo731 struct {
	Books    [][]int
	Overlaps [][]int
}

func Constructor731() MyCalendarTwo731 {
	return MyCalendarTwo731{
		Books:    make([][]int, 0),
		Overlaps: make([][]int, 0),
	}
}

func (this *MyCalendarTwo731) Book731(startTime int, endTime int) bool {
	if this.checkOverlapping731(startTime, endTime) {
		return false
	}

	this.addOverlaps731(startTime, endTime)
	this.Books = append(this.Books, []int{startTime, endTime})
	return true
}

func (this *MyCalendarTwo731) checkOverlapping731(startTime int, endTime int) bool {
	for i := 0; i < len(this.Overlaps); i++ {
		curr := this.Overlaps[i]
		if startTime < curr[1] && curr[0] < endTime {
			return true
		}
	}
	return false
}

func (this *MyCalendarTwo731) addOverlaps731(startTime int, endTime int) {
	for i := 0; i < len(this.Books); i++ {
		curr := this.Books[i]
		start := max(startTime, curr[0])
		end := min(endTime, curr[1])

		if start < end {
			this.Overlaps = append(this.Overlaps, []int{start, end})
		}
	}
}
