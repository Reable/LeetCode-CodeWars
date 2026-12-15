package tasks

type Data981 struct {
	Value     string
	Timestamp int
}

type TimeMap981 struct {
	data map[string][]Data981
}

func Constructor981() TimeMap981 {
	return TimeMap981{
		data: make(map[string][]Data981),
	}
}

func (this *TimeMap981) Set(key string, value string, timestamp int) {
	this.data[key] = append(this.data[key], Data981{Value: value, Timestamp: timestamp})
}

func (this *TimeMap981) Get(key string, timestamp int) string {
	right := -1
	l, r := 0, len(this.data[key])-1

	for l <= r {
		mid := l + (r-l)/2
		if this.data[key][mid].Timestamp <= timestamp {
			right = mid
			l = mid + 1
		} else if this.data[key][mid].Timestamp > timestamp {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}

	if right == -1 {
		return ""
	}

	return this.data[key][right].Value
}
