package main

import "fmt"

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

func create(ele []int) *LinkedList {
	var pre *ListNode
	var node *ListNode
	var list *LinkedList
	for i := len(ele) - 1; i >= 0; i-- {
		node := &ListNode{Val: ele[i], Next: pre}
		pre = node
	}
	list = &LinkedList{
		Head: node, Size: len(ele),
	}
	return list
}
