package main

import "fmt"

func main() {
	ll := &LinkedList{}
	ll.Add(1)
	ll.Add(2)
	ll.Add(3)
	ll.Add(4)
	ll.Add(5)
	ll.Add(6)
	ll.Print()
	ll.Remove(3)
	ll.Print()
	fmt.Println(ll.Search(2))
	fmt.Println(ll.Search(3))
}

type LinkedList struct {
	Head *Node
	Size int
}
type Node struct {
	Value int
	Next  *Node
}

func (object *LinkedList) Add(element int) {
	newNode := &Node{Value: element}
	if object.Head == nil {
		object.Head = newNode
	} else {
		node := object.Head
		for node != nil && node.Next != nil {
			node = node.Next
		}
		node.Next = newNode
	}
}

func (object *LinkedList) Remove(element int) {
	node := object.Head
	var previous *Node
	for node != nil {
		if node.Value == element {
			break
		} else {
			previous = node
			node = node.Next
		}

	}
	if node != nil {
		if previous.Next != nil {
			previous.Next = node.Next
		}
	}

}
func (object *LinkedList) Search(element int) bool {
	node := object.Head

	for node != nil {
		if node.Value == element {
			return true
		}
		node = node.Next
	}
	return false
}

func (object *LinkedList) Print() {
	node := object.Head

	for node != nil {
		fmt.Println(node.Value)
		node = node.Next
	}
}
