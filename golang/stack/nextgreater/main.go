package main

import "fmt"

func main() {
	// fmt.Println(findNextGreater([]int{10, 12, 9, 45, 87, 72, 34}))
	fmt.Println(findNextGreater([]int{5, 15, 10, 8, 6, 12, 9, 18}))
}

func findNextGreater(nums []int) map[int]int {
	ans := map[int]int{}
	n := len(nums)
	ans[nums[n-1]] = -1
	stack := New()
	stack.push(nums[n-1])
	for i := n - 2; i >= 0; i-- {
		for stack.len() > 0 && nums[i] > stack.peek() {
			stack.pop()
		}
		if stack.len() == 0 {
			ans[nums[i]] = -1
		} else if nums[i] < stack.peek() {
			ans[nums[i]] = stack.peek()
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
