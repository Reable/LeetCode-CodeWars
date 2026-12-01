package tasks

import "slices"

type MyHashSet705 struct {
	Storage [][]int
}

func Constructor705() MyHashSet705 {
	hash := MyHashSet705{}
	hash.Storage = make([][]int, 0)

	for range 10 {
		hash.Storage = append(hash.Storage, []int{})
	}

	return hash
}

func (this *MyHashSet705) Add705(key int) {
	id := this.hash705(key)
	if slices.Contains(this.Storage[id], key) {
		return
	}
	this.Storage[id] = append(this.Storage[id], key)
}

func (this *MyHashSet705) Remove705(key int) {
	id := this.hash705(key)
	findId := -1

	for i, value := range this.Storage[id] {
		if value == key {
			findId = i
		}
	}

	if findId == -1 {
		return
	}

	this.Storage[id] = append(
		this.Storage[id][:findId],
		this.Storage[id][findId+1:]...,
	)
}

func (this *MyHashSet705) Contains705(key int) bool {
	return slices.Contains(this.Storage[this.hash705(key)], key)
}

func (this *MyHashSet705) hash705(num int) int {
	return num % 10
}
