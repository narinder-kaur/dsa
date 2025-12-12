package main

import "fmt"

func reverseBetween(head *ListNode, left int, right int) *ListNode {
	var leftPrev *ListNode
	var rightPrev *ListNode
	curr := head
	counter := 1
	for counter < left {
		leftPrev = curr
		curr = curr.Next
		counter++
	}

	leftNext := curr.Next
	leftNode := curr

	for counter < right {
		rightPrev = curr
		curr = curr.Next
		counter++
	}
	if counter <= 1 {
		return head
	}
	rightNext := curr.Next
	rightNode := curr
	if leftNode == rightNode {
		return head
	}

	// now change the pointers
	rightNode.Next = leftNext
	leftNode.Next = rightNext
	if rightPrev != nil {
		rightPrev.Next = leftNode
	}
	if leftPrev != nil {
		leftPrev.Next = rightNode
	}
	return head

}

type ListNode struct {
	Val  int
	Next *ListNode
}

type LinkedList struct {
	Head *ListNode
	Size int
}

func (object *LinkedList) Print() {
	node := object.Head

	for node != nil {
		fmt.Println(node.Val)
		node = node.Next
	}
}

func main() {
	list_2 := &ListNode{Val: 5}
	list_1 := &ListNode{Val: 3, Next: list_2}
	curr := reverseBetween(list_1, 1, 2)
	for curr != nil {
		fmt.Println(curr.Val)
		curr = curr.Next
	}
}
