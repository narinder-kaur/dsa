package main

import "fmt"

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

func main() {
	PrintNode(reverselist(create([]int{1, 2, 3, 4, 5, 6})))
}

func reverselist(node *ListNode) *ListNode {
	curr := node
	var prev, next *ListNode
	if node == nil || node.Next == nil {
		return node
	}
	for curr != nil {
		next = curr.Next
		curr.Next = prev
		prev = curr
		curr = next
	}
	return prev
}

// 1->2->3->4->5->6
// 6->5->4->3->2->1
