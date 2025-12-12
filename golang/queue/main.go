package main

import "fmt"

func main() {
	q := &Queue{}
	q.enqueue(2)
	q.enqueue(3)
	q.enqueue(4)
	fmt.Println(q.peek())
	fmt.Println(q.dequeue())
	fmt.Println(q.peek())
	fmt.Println(q.dequeue())
	fmt.Println(q.peek())
	fmt.Println(q.dequeue())
	fmt.Println(q.peek())
	fmt.Println(q.dequeue())
}

type Queue struct {
	first  *Node
	length int
	last   *Node
}

type Node struct {
	Value int
	Next  *Node
}

func (this *Queue) enqueue(e int) {
	node := &Node{Value: e}
	if this.length == 0 {
		this.first = node
		this.last = node
	} else {
		this.last.Next = node
		this.last = node
	}

	this.length++
}
func (this *Queue) dequeue() int {
	if this.length > 0 {
		val := this.first.Value
		this.first = this.first.Next
		this.length--
		return val
	}
	return -1
}

func (this *Queue) peek() int {
	if this.length > 0 {
		return this.first.Value
	}
	return -1
}
