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
	PrintNode(swapPairs(create([]int{1, 2, 3, 4, 5, 6, 7})))
}

func swapPairs(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}

	curr := head
	head = curr.Next
	next := curr.Next.Next
	curr.Next.Next = curr
	curr.Next = next
	prev := curr
	curr = curr.Next
	for curr != nil && curr.Next != nil {
		next = curr.Next.Next
		curr.Next.Next = curr
		prev.Next = curr.Next
		prev = curr
		curr.Next = next
		curr = curr.Next
	}
	return head
}

// 1->2->3->4->5->6->7
// 2->1->3->4->5->6->7
// 2->1->4->3->6->5->7
