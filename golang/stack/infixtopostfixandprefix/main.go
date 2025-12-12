package main

import "fmt"

func main() {
	fmt.Println(convertInfixToPostfix("A+B*C+D"), "ABC*+D+")
	fmt.Println(convertInfixToPrefix("A+B*C+D"), "+A+*BCD")
}

func convertInfixToPrefix(str string) string {
	result := ""
	stack := New()
	for i := len(str) - 1; i >= 0; i-- {
		c := string(str[i])
		if ("A" <= c && c <= "Z") || ("c" <= c && c <= "z") || ("0" <= c && c <= "9") {
			result += c
		} else if c == "(" {
			stack.push(c)
		} else if c == ")" {
			for stack.peek() != "(" {
				result += stack.pop().(string)
			}
			stack.pop()
		} else { // all others are operators
			prec := getPrecedence(c)
			for stack.len() > 0 && (getPrecedence(stack.peek().(string)) >= prec) {
				result += stack.pop().(string)
			}
			stack.push(c)
		}
	}
	for stack.len() > 0 {
		result += stack.pop().(string)
	}
	return reverseString(result)
}

func reverseString(str string) string {
	reverse := ""
	for i := len(str) - 1; i >= 0; i-- {
		reverse += string(str[i])
	}
	return reverse
}

func convertInfixToPostfix(str string) string {
	result := ""
	stack := New()
	for _, char := range str {
		c := string(char)
		if ("A" <= c && c <= "Z") || ("c" <= c && c <= "z") || ("0" <= c && c <= "9") {
			result += c
		} else if c == "(" {
			stack.push(c)
		} else if c == ")" {
			for stack.peek() != "(" {
				result += stack.pop().(string)
			}
			stack.pop()
		} else { // all others are operators
			prec := getPrecedence(c)
			for stack.len() > 0 && (getPrecedence(stack.peek().(string)) >= prec) {
				result += stack.pop().(string)
			}
			stack.push(c)
		}
	}
	for stack.len() > 0 {
		result += stack.pop().(string)
	}
	return result
}

func getPrecedence(char string) int {

	switch char {
	case "^":
		return 3
	case "*":
		fallthrough
	case "/":
		return 2
	case "+":
		fallthrough
	case "-":
		return 1
	}
	return 0
}

// /////////////////////////////
type Node struct {
	Value    interface{}
	Previous *Node
}

type Stack struct {
	Length int
	Node   *Node
}

func (s *Stack) len() int {
	return s.Length
}

func (s *Stack) peek() interface{} {
	if s.len() > 0 {
		return s.Node.Value
	}
	return nil
}

func (s *Stack) pop() interface{} {
	if s.len() > 0 {
		val := s.Node.Value
		s.Node = s.Node.Previous
		s.Length--
		return val
	}
	return -1
}

func (s *Stack) push(e interface{}) {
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
