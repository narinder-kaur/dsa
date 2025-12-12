package main

import "fmt"

func main() {
	mat := [][]int{
		{0, 1, 1},
		{0, 0, 1},
		{0, 0, 0},
	}

	fmt.Println(findCelebrity(mat))
}

func findCelebrity(mat [][]int) int {
	stack := New()
	for i := 0; i < len(mat); i++ {
		stack.push(i)
	}

	for stack.len() >= 2 {
		a := stack.pop()
		b := stack.pop()

		if mat[a][b] == 1 {
			stack.push(b)
		} else {
			stack.push(a)
		}
	}

	celeb := stack.pop()

	for i := 0; i < len(mat); i++ {
		if celeb != i {
			if mat[celeb][i] == 1 || mat[i][celeb] == 0 {
				return -1
			}
		}
	}
	return celeb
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
