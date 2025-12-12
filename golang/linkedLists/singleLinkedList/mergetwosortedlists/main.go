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
	PrintNode(mergeSortedLists(create([]int{1, 4, 6, 7}), create([]int{2, 3, 8, 9})))
}

func mergeSortedLists(l1 *ListNode, l2 *ListNode) *ListNode {
	if l1 == nil {
		return l2
	}
	if l2 == nil {
		return l1
	}
	var head *ListNode
	var l1_cursor, l2_cursor, tail *ListNode
	if l1.Val < l2.Val {
		head, tail, l1_cursor, l2_cursor = l1, l1, l1.Next, l2
	} else {
		head, tail, l2_cursor, l1_cursor = l2, l2, l2.Next, l1
	}
	for l1_cursor != nil && l2_cursor != nil {
		if l1_cursor.Val < l2_cursor.Val {
			tail.Next = l1_cursor
			tail = tail.Next
			l1_cursor = l1_cursor.Next
		} else {
			tail.Next = l2_cursor
			tail = tail.Next
			l2_cursor = l2_cursor.Next
		}
	}

	if l1_cursor != nil {
		tail.Next = l1_cursor
	}
	if l2_cursor != nil {
		tail.Next = l2_cursor
	}
	return head
}
