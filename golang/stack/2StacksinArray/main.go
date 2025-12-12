package main

import "fmt"

type TwoStacks struct {
	data     []int
	capacity int
	top1     int
	top2     int
}

func main() {
	stack := &TwoStacks{
		capacity: 20,
	}
	stack.init()
	stack.push1(10)
	stack.print1()
	stack.print2()
	stack.push1(20)
	stack.print1()
	stack.print2()
	stack.push2(40)
	stack.print1()
	stack.print2()
	stack.push2(20)
	stack.print1()
	stack.print2()
	stack.pop1()
	stack.print1()
	stack.print2()
	stack.pop2()
	stack.print1()
	stack.print2()
	stack.pop1()
	stack.print1()
	stack.print2()
	stack.pop2()
	stack.print1()
	stack.print2()
	fmt.Println(stack.size1(), stack.size2())
}
func (stack *TwoStacks) init() {
	stack.top1 = -1
	stack.top2 = stack.capacity
	stack.data = make([]int, stack.capacity)
	for i := 0; i < stack.capacity; i++ {
		stack.data = append(stack.data, 0)
	}
}

func (stack *TwoStacks) push1(ele int) {
	if stack.top1 < stack.top2 {
		stack.top1++
		stack.data[stack.top1] = ele
	}
}
func (stack *TwoStacks) push2(ele int) {
	if stack.top1 < stack.top2 {
		stack.top2--
		stack.data[stack.top2] = ele
	}
}
func (stack *TwoStacks) pop1() int {
	if stack.top1 >= 0 {
		data := stack.data[stack.top1]
		stack.data[stack.top1] = 0
		stack.top1--
		return data
	}
	return -1
}
func (stack *TwoStacks) pop2() int {
	if stack.top2 <= stack.capacity {
		data := stack.data[stack.top2]
		stack.data[stack.top2] = 0
		stack.top2++
		return data
	}
	return -1
}
func (stack *TwoStacks) size1() int {
	return stack.top1 + 1
}
func (stack *TwoStacks) size2() int {
	return stack.capacity - stack.top2
}

func (stack *TwoStacks) print2() {
	for i := stack.capacity; i > stack.top1; i-- {
		if stack.data[i] != 0 {
			fmt.Print(stack.data[i], ",")
		}
	}
	fmt.Println("")
}
func (stack *TwoStacks) print1() {
	for i := 0; i < stack.top2; i++ {
		if stack.data[i] != 0 {
			fmt.Print(stack.data[i], ",")
		}
	}
	fmt.Println("")
}

// 1->2->3->4->5->6->7
// 1->2->3->4->7->6->5
// 1->7->2->6->3->5->4
