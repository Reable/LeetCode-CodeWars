package tasks

func DistributeCandies575(candyType []int) int {
	unique := make(map[int]struct{})

	for _, v := range candyType {
		unique[v] = struct{}{}
	}

	return min(len(unique), len(candyType)/2)
}
