package tasks

type Pair706 struct {
	key   int
	value int
}
type MyHashMap706 struct {
	Values [][]Pair706
}

func Constructor706() MyHashMap706 {
	return MyHashMap706{
		Values: make([][]Pair706, 1000),
	}
}

func (this *MyHashMap706) Put706(key int, value int) {
	id := this.getIndex706(key)
	for i, pair := range this.Values[id] {
		if pair.key == key {
			this.Values[id][i].value = value
			return
		}
	}

	this.Values[id] = append(this.Values[id], Pair706{key, value})
}

func (this *MyHashMap706) Get706(key int) int {
	id := this.getIndex706(key)

	for _, pair := range this.Values[id] {
		if pair.key == key {
			return pair.value
		}
	}
	return -1
}

func (this *MyHashMap706) Remove706(key int) {
	id := this.getIndex706(key)

	index := -1

	for i, pair := range this.Values[id] {
		if pair.key == key {
			index = i
			break
		}
	}

	if index == -1 {
		return
	}

	this.Values[id] = append(this.Values[id][:index], this.Values[id][index+1:]...)
}

func (this *MyHashMap706) getIndex706(key int) int {
	return key % 1000
}

/**
 * Your MyHashMap object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Put(key,value);
 * param_2 := obj.Get(key);
 * obj.Remove(key);
 */
