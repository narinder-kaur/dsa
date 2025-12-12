package main

import "fmt"

func main() {
	stack := &Stack{}
	stack.push(10)
	fmt.Println(stack.getMin())
	stack.push(5)
	fmt.Println(stack.getMin())
	stack.push(40)
	fmt.Println(stack.getMin())
	stack.push(-3)
	fmt.Println(stack.getMin())
	stack.push(2)
	fmt.Println(stack.getMin())
	stack.push(1)
	fmt.Println(stack.getMin())
	stack.pop()
	fmt.Println("Min", stack.getMin())
	stack.pop()
	fmt.Println(stack.getMin())
	stack.pop()
	fmt.Println(stack.getMin())
	stack.pop()
	fmt.Println(stack.getMin())
	stack.pop()
	fmt.Println(stack.getMin())
	stack.pop()
	fmt.Println(stack.getMin())
}

type Stack struct {
	Node *Node
	size int
	min  int
}

type Node struct {
	val  int
	next *Node
}

func (stack *Stack) push(ele int) {
	node := &Node{
		val: ele,
	}
	if stack.Node != nil {
		oldNode := stack.Node
		node.next = oldNode
		if stack.min >= ele {
			node.val = 2*ele - stack.min
			stack.min = ele
		}
	} else {
		stack.min = ele
	}

	stack.Node = node
	stack.size++
}
func (stack *Stack) pop() int {
	result := stack.Node.val
	min := stack.min
	if result <= 2*min {
		stack.min = 2*stack.getMin() - result
		result = min
	}

	stack.Node = stack.Node.next
	stack.size--
	return result

}
func (stack *Stack) peek() int {
	result := stack.Node.val
	min := 2 * stack.min
	if result <= 0 {
		stack.min = 2*stack.getMin() - result
		result = min
	}
	return result
}
func (stack *Stack) getMin() int {
	return stack.min
}
