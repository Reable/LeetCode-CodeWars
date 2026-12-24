package tasks

type MyQueue232 struct {
	input  []int
	output []int
}

func Constructo232() MyQueue232 {
	return MyQueue232{}
}

func (this *MyQueue232) Push(x int) {
	this.input = append(this.input, x)
}

func (this *MyQueue232) transfer() {
	if len(this.output) == 0 {
		for len(this.input) > 0 {
			n := len(this.input)
			elem := this.input[n-1]

			this.output = append(this.output, elem)
			this.input = this.input[:n-1]
		}
	}
}

func (this *MyQueue232) Pop() int {
	this.transfer()

	if len(this.output) == 0 {
		return -1
	}

	elem := this.output[len(this.output)-1]
	this.output = this.output[:len(this.output)-1]
	return elem
}

func (this *MyQueue232) Peek() int {
	this.transfer()

	if len(this.output) == 0 {
		return -1
	}

	return this.output[len(this.output)-1]
}

func (this *MyQueue232) Empty() bool {
	return len(this.input) == 0 && len(this.output) == 0
}

/**
 * Your MyQueue object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param_2 := obj.Pop();
 * param_3 := obj.Peek();
 * param_4 := obj.Empty();
 */
