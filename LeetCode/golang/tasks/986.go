package tasks

func IntervalIntersection986(firstList [][]int, secondList [][]int) [][]int {
	result := [][]int{}
	p1 := 0
	p2 := 0

	for p1 < len(firstList) && p2 < len(secondList) {
		if max(firstList[p1][0], secondList[p2][0]) <= min(firstList[p1][1], secondList[p2][1]) {
			result = append(result, []int{
				max(firstList[p1][0], secondList[p2][0]),
				min(firstList[p1][1], secondList[p2][1]),
			})
		}

		if firstList[p1][1] > secondList[p2][1] {
			p2++
		} else {
			p1++
		}
	}

	return result
}
