package main

import "fmt"

func main() {
	fmt.Println(findStockSpan([]int{60, 10, 20, 40, 35, 30, 50, 70, 65}))
}

// previous greater logic
func findStockSpan(stocks []int) []int {
	result := []int{}
	total := len(stocks)
	stack := New()
	stack.push(0)
	result = append(result, 1)
	for i := 1; i < total; i++ {
		for stack.len() > 0 && stocks[stack.peek()] <= stocks[i] {
			stack.pop()
		}
		if stack.len() == 0 {
			result = append(result, i+1)
		} else {
			result = append(result, i-stack.peek())
		}
		stack.push(i)
	}
	return result
}

// //////////////////////////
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
