package main

import "fmt"

type ListNode struct {
	Val  string
	Next *ListNode
}

func create(ele []string) *ListNode {
	var pre *ListNode
	var node *ListNode
	for i := len(ele) - 1; i >= 0; i-- {
		node = &ListNode{Val: ele[i], Next: pre}
		pre = node
	}
	return node
}

func main() {
	fmt.Println(findIfPalindrom(create([]string{"s", "a", "b", "b", "a", "s"})))
}

func findIfPalindrom(node *ListNode) bool {
	mid := findMid(node)
	reverse(mid)
	slow, fast := node, mid.Next
	for fast != nil {
		if slow.Val != fast.Val {
			return false
		}
		slow = slow.Next
		fast = fast.Next
	}
	return true
}

func findMid(node *ListNode) *ListNode {
	slow, fast := node, node
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	return slow
}

func reverse(node *ListNode) *ListNode {
	curr := node.Next
	firstNode := node
	var prev *ListNode
	for curr != nil {
		next := curr.Next
		curr.Next = prev
		prev = curr
		curr = next
	}
	firstNode.Next = prev
	return node
}
