package main

import "fmt"

func main() {
	cache := NewCache(5)
	cache.print()
	cache.set(1, 10)
	cache.print()
	cache.set(2, 20)
	cache.print()
	cache.set(3, 30)
	cache.print()
	cache.get(1)
	cache.print()
}

type ListNode struct {
	Val  int
	Key  int
	Next *ListNode
	Prev *ListNode
}

// func create(data map[int]int) *ListNode {
// 	var pre *ListNode
// 	var node *ListNode
// 	var firstNode *ListNode
// 	for key, value := range data {

// 		node = &ListNode{Key: key, Val: value}
// 		if firstNode == nil {
// 			firstNode = node
// 		}
// 		if pre != nil {
// 			pre.Next = node
// 			node.Prev = pre
// 		}
// 		pre = node
// 	}
// 	return firstNode
// }

func PrintNode(node *ListNode) {
	curr := node
	for curr != nil {
		fmt.Printf("%d => %d\n", curr.Key, curr.Val)
		curr = curr.Next
		if curr == node {
			break
		}
	}
}

type LRUCache struct {
	size  int
	cache map[int]*ListNode
	tail  *ListNode
	head  *ListNode
}

func (cache *LRUCache) get(key int) int {
	if val, exists := cache.cache[key]; exists {
		cache.removeNode(val)
		cache.addNode(val)
		return key
	}
	return -1
}

func (cache *LRUCache) set(key int, val int) {
	if cache.get(key) == -1 {
		if len(cache.cache) == cache.size {
			// remove if cache is at full capacity
			if !cache.removeTailNode() {
				delete(cache.cache, key)
			}
		}
		// insert new

		cache.addNode(&ListNode{
			Key: key,
			Val: val,
		})
	}
}

func (cache *LRUCache) addNode(node *ListNode) *ListNode {
	node.Next = nil
	if cache.tail == nil {
		cache.tail = node
		cache.head.Next = cache.tail
		cache.tail.Prev = cache.head
	} else {
		cache.tail.Next = node
		node.Prev = cache.tail
		cache.tail = node
	}

	cache.cache[node.Key] = node
	return node
}

func (cache *LRUCache) removeTailNode() bool {
	lastNode := cache.tail
	secondLastNode := lastNode.Prev
	cache.tail = secondLastNode
	secondLastNode.Next = nil
	delete(cache.cache, lastNode.Key)
	return true
}

func (cache *LRUCache) removeNode(node *ListNode) bool {
	lastNode := cache.tail
	if lastNode == node {
		secondLastNode := lastNode.Prev
		cache.tail = secondLastNode
		secondLastNode.Next = nil
	} else {
		node.Prev.Next = node.Next
		node.Next.Prev = node.Prev
	}
	delete(cache.cache, node.Key)
	return true
}
func (cache *LRUCache) print() {
	fmt.Println("Key => Val")
	PrintNode(cache.head.Next)
	fmt.Println("\n\n")
}

func NewCache(size int) *LRUCache {
	cache := &LRUCache{size: size,
		cache: make(map[int]*ListNode),
		head:  &ListNode{Key: -1, Val: -1},
	}

	return cache
}

//clone
// find cycle in LL and remove
