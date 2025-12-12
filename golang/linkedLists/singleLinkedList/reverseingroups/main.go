package main

import "fmt"

func main() {
	PrintNode(reverseList(create([]int{1, 2, 3, 4, 5, 5, 7}), 3))
}

type ListNode struct {
	Val  int
	Next *ListNode
}

func create(ele []int) *ListNode {
	var pre *ListNode
	var node *ListNode
	for i := len(ele) - 1; i >= 0; i-- {
		node = &ListNode{Val: ele[i], Next: pre}
		pre = node
	}
	return node
}

func PrintNode(node *ListNode) {
	for node != nil {
		fmt.Print(node.Val, ",")
		node = node.Next
	}
}

func reverseList(head *ListNode, size int) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}

	curr := head
	var prev *ListNode
	counter := 1
	var next *ListNode
	for curr != nil && counter <= size {
		next = curr.Next
		curr.Next = prev
		prev = curr
		curr = next
		counter++
	}
	if next != nil {
		restHead := reverseList(next, size)
		head.Next = restHead
	}
	return prev
}
