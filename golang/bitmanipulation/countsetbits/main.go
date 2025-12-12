package main

import (
	"fmt"
)

func main() {
	n := 16
	fmt.Printf("%b\n", n)
	fmt.Println(countSetBit(n))
	fmt.Println(countSetBit2(n))
}

func countSetBit(n int) int {
	count := 0
	for ; n != 0; count++ {
		n = n & (n - 1)
	}
	return count
}

func countSetBit2(n int) int {
	count := 0
	for n != 0 {
		if n&1 != 0 {
			count++
		}
		n = n >> 1
	}
	return count
}
