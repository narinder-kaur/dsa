package main

import "fmt"

func main() {
	var swapped *LinkedList
	var list *LinkedList
	list = create([]int{1, 2, 3, 4, 5, 6})
	list.Print()
	fmt.Println("")
	swapped = swapList(list, 2, 5)
	swapped.Print()
	fmt.Print("\n\n")
	list = create([]int{1, 2, 3, 4, 5, 6})
	list.Print()
	fmt.Println("")
	swapped = swapList(list, 1, 5)
	swapped.Print()

	fmt.Print("\n\n")
	list = create([]int{1, 2, 3, 4, 5, 6})
	list.Print()
	fmt.Println("")
	swapped = swapList(list, 2, 6)
	swapped.Print()

	fmt.Print("\n\n")
	list = create([]int{1, 2, 3, 4, 5, 6})
	list.Print()
	fmt.Println("")
	swapped = swapList(list, 1, 6)
	swapped.Print()

	fmt.Print("\n\n")
	list = create([]int{1, 2, 3, 4, 5, 6})
	list.Print()
	fmt.Println("")
	swapped = swapList(list, 1, 7)
	swapped.Print()

	fmt.Print("\n\n")
	list = create([]int{7, 9, 6, 6, 7, 8, 3, 0, 9, 5})
	list.Print()
	fmt.Println("")
	swappedNode := swapNodes(list.Head, 5)
	PrintNode(swappedNode)
}

func swapNodes(head *ListNode, k int) *ListNode {
	var prev1 *ListNode
	var prev2 *ListNode
	var firstNode *ListNode
	var secondNode *ListNode
	curr := head
	curr2 := head
	counter := 1
	for curr != nil {
		if counter == k {
			firstNode = curr
			break
		}
		prev1 = curr
		curr = curr.Next
		counter++
	}
	for curr.Next != nil {
		prev2 = curr2
		curr2 = curr2.Next
		secondNode = curr2
		curr = curr.Next
	}

	if firstNode == nil || secondNode == nil {
		return head
	}
	// two consecutive swapping
	if firstNode.Next == secondNode {
		temp := secondNode.Next
		secondNode.Next = firstNode
		firstNode.Next = temp
	} else {
		// non consecutive swapping
		temp := secondNode.Next
		secondNode.Next = firstNode.Next
		firstNode.Next = temp
	}
	// if first element is head
	if prev1 == nil {
		head = secondNode
		prev2.Next = firstNode
	} else {
		// if first element is not head
		prev1.Next = secondNode
		if prev2 != firstNode {
			prev2.Next = firstNode
		}
	}
	return head
}

// list, first index and second index
func swapList(list *LinkedList, first, second int) *LinkedList {
	head := list.Head
	var prev1 *ListNode
	var prev2 *ListNode
	var firstNode *ListNode
	var secondNode *ListNode
	curr := head
	for curr != nil {
		if curr.Val == first {
			firstNode = curr
			break
		}
		prev1 = curr
		curr = curr.Next
	}
	for curr != nil {
		if curr.Val == second {
			secondNode = curr
			break
		}
		prev2 = curr
		curr = curr.Next
	}

	if firstNode == nil || secondNode == nil {
		return list
	}

	temp := secondNode.Next
	secondNode.Next = firstNode.Next
	firstNode.Next = temp
	if prev1 == nil {
		head = secondNode
		prev2.Next = firstNode
	} else {
		prev1.Next = secondNode
		prev2.Next = firstNode
	}
	list.Head = head
	return list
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
		fmt.Print(node.Val, ",")
		node = node.Next
	}
}

func PrintNode(node *ListNode) {
	for node != nil {
		fmt.Print(node.Val, ",")
		node = node.Next
	}
}

func create(ele []int) *LinkedList {
	var pre *ListNode
	var node *ListNode
	var list *LinkedList
	for i := len(ele) - 1; i >= 0; i-- {
		node = &ListNode{Val: ele[i], Next: pre}
		pre = node
	}
	list = &LinkedList{
		Head: node, Size: len(ele),
	}
	return list
}
