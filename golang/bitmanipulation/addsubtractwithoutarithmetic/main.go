package main

import "fmt"

func main() {
	fmt.Println(add(4, 8))
	fmt.Println(subtract(18, 1))
}

// 4 -> 0100
// 13 ->1101
// carry := 1000
// a = 1001
// b = 1000
// carry = 1000<<1 = 10000
// a = 0001
// b = 10000
// carry = 0000
// a = 10001 -> 17 return
func add(a, b int) int {
	for b > 0 {
		carry := (a & b) << 1
		a = a ^ b
		b = carry
	}
	return a
}

func subtract(a, b int) int {
	for b > 0 {
		borrow := (^a & b) << 1
		a = a ^ b
		b = borrow
	}
	return a

	// 8 -> 1000
	// 5 -> 0101
	// 3 -> 0011
	// ^8 & 5 -> 0111 & 1010 -> 0010 -> 0001
	// 8 ^ 5 -> 1101
}
