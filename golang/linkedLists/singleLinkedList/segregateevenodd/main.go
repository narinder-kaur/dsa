package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func main() {
	list_10 := &ListNode{Val: 10}
	list_9 := &ListNode{Val: 9, Next: list_10}
	list_8 := &ListNode{Val: 8, Next: list_9}
	list_7 := &ListNode{Val: 7, Next: list_8}
	list_6 := &ListNode{Val: 6, Next: list_7}
	list_5 := &ListNode{Val: 5, Next: list_6}
	list_4 := &ListNode{Val: 4, Next: list_5}
	list_3 := &ListNode{Val: 3, Next: list_4}
	list_2 := &ListNode{Val: 2, Next: list_3}
	list_1 := &ListNode{Val: 1, Next: list_2}

	curr := oddEvenList2(list_1)
	for curr != nil {
		fmt.Println(curr.Val)
		curr = curr.Next
	}
}

func oddEvenList(head *ListNode) *ListNode {
	var oStart *ListNode = &ListNode{Val: -1}
	var eStart *ListNode = &ListNode{Val: -1}
	var oEnd = oStart
	var eEnd = eStart
	curr := head
	for curr != nil {
		if (curr.Val)%2 == 0 {
			eEnd.Next = curr
			eEnd = curr
		} else {
			oEnd.Next = curr
			oEnd = curr
		}
		curr = curr.Next
	}
	oEnd.Next = eStart.Next
	return oStart.Next
}

func oddEvenList2(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	var os, oe, es, ee *ListNode
	curr := head

	for curr != nil {
		if curr.Val%2 == 0 {
			if es == nil {
				es, ee = curr, curr
			} else {
				ee.Next = curr
				ee = ee.Next
			}

		} else {
			if os == nil {
				os, oe = curr, curr
			} else {
				oe.Next = curr
				oe = oe.Next
			}

		}
		curr = curr.Next
	}

	if os == nil || es == nil {
		return head
	}
	oe.Next = es
	return os
}
