package main

import "fmt"

func main() {
	PrintNode(removeDuplicate(create([]int{1, 2, 2, 3, 4, 5, 5, 6, 7, 7, 7, 7, 7, 9})))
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

func removeDuplicate(head *ListNode) *ListNode {
	curr := head
	for curr != nil && curr.Next != nil {
		if curr.Val == curr.Next.Val {
			curr.Next = curr.Next.Next
		} else {
			curr = curr.Next
		}
	}
	return head
}
