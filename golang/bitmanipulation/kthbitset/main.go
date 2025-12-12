package main

import "fmt"

func main() {

	fmt.Println(checkIfNthBitSet(5, 1))
	fmt.Println(checkIfNthBitSet(10, 3))
}

func checkIfNthBitSet(num int, k int) bool {
	fmt.Println(fmt.Sprintf("%b", num), k)
	// fmt.Println((1 << (k - 1) & num), (1 << k & num))
	return (1 << (k - 1) & num) != 0
}
