package main

import "fmt"

func main() {
	// fmt.Println(findNextSmaller([]int{10, 12, 9, 45, 87, 72, 34}))
	fmt.Println(findNextSmaller([]int{25, 15, 10, 8, 6, 12, 9, 18}))
}

func findNextSmaller(nums []int) []int {
	ans := []int{}
	n := len(nums)
	ans = append(ans, -1)
	stack := New()
	stack.push(nums[n-1])
	for i := n - 2; i >= 0; i-- {
		for stack.len() > 0 && nums[i] <= stack.peek() {
			stack.pop()
		}
		if stack.len() == 0 {
			ans = append(ans, -1)
		} else if nums[i] > stack.peek() {
			ans = append(ans, stack.peek())
		}
		stack.push(nums[i])
	}

	return reverseArr(ans)
}

func reverseArr(arr []int) []int {
	l := 0
	r := len(arr) - 1
	for l < r {
		arr[l], arr[r] = arr[r], arr[l]
		l++
		r--
	}
	return arr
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
