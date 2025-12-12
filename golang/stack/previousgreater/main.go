package main

import "fmt"

func main() {
	// fmt.Println(findPreviousGreater([]int{10, 12, 9, 45, 87, 72, 34}))
	fmt.Println(findPreviousGreater([]int{25, 15, 10, 8, 6, 12, 9, 18}))
}

func findPreviousGreater(nums []int) []int {
	ans := []int{}
	n := len(nums)
	ans = append(ans, -1)
	stack := New()
	stack.push(nums[0])
	for i := 1; i < n; i++ {
		for stack.len() > 0 && nums[i] >= stack.peek() {
			stack.pop()
		}
		if stack.len() == 0 {
			ans = append(ans, -1)
		} else { // if nums[i] < stack.peek()
			ans = append(ans, stack.peek())
		}
		stack.push(nums[i])
	}
	return ans
}

// /////////////////////////////
type Node struct {
	Value    int
	Previous *Node
}

type Stack struct {
	Length int
	Node   *Node
}

func (s *Stack) len() int {
	return s.Length
}

func (s *Stack) peek() int {
	if s.len() > 0 {
		return s.Node.Value
	}
	return -1
}

func (s *Stack) pop() int {
	if s.len() > 0 {
		val := s.Node.Value
		s.Node = s.Node.Previous
		s.Length--
		return val
	}
	return -1
}

func (s *Stack) push(e int) {
	node := &Node{
		Value:    e,
		Previous: s.Node,
	}
	s.Node = node
	s.Length++
}

func New() *Stack {
	return &Stack{}
}
