type StackItem struct {
	val int
	minVal int
}

type MinStack struct {
	stack []StackItem
}

func Constructor() MinStack {
	return MinStack{
		stack: make([]StackItem, 0),
	}
}

func (this *MinStack) Push(val int) {
	minVal := val
	if len(this.stack) > 0 {
		minVal = min(minVal, this.stack[len(this.stack)-1].minVal)
	}
	this.stack = append(this.stack, StackItem{val: val, minVal: minVal})
}

func (this *MinStack) Pop() {
	this.stack = this.stack[:len(this.stack)-1]
}

func (this *MinStack) Top() int {
	item := this.stack[len(this.stack)-1]
	return item.val
}

func (this *MinStack) GetMin() int {
	item := this.stack[len(this.stack)-1]
	return item.minVal
}
