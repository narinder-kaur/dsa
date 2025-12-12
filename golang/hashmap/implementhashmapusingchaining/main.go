package main

import "fmt"

func main() {
	m := Map()
	m.insert(1, 3)
	m.insert(7, 4)
	m.insert(9, 7)
	m.insert(2, 8)
	m.print()
}

type HashMap struct {
	nums [7]*LinkedList
}

func Map() *HashMap {
	return &HashMap{
		nums: [7]*LinkedList{},
	}
}

func (obj *HashMap) insert(a int, val int) {
	if obj.nums[obj.calculateKey(a)] != nil {
		obj.nums[obj.calculateKey(a)].Add(val)
	} else {
		obj.nums[obj.calculateKey(a)] = &LinkedList{Head: &Node{Value: val}}
	}
}
func (obj *HashMap) calculateKey(a int) int {
	return a % (7)
}
func (obj *HashMap) print() {
	for i, j := range obj.nums {
		if j != nil {
			fmt.Printf("%d:", i)
			j.Print()
		}
	}
}

func (obj *HashMap) remove(a int) {
	if obj.nums[obj.calculateKey(a)] != nil {
		obj.nums[obj.calculateKey(a)].Remove(a)
	}
}

// //////////////////////////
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
