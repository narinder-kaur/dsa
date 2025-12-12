package main

import "fmt"

func main() {
	n := 19
	fmt.Printf("original bits: %b\n", n)
	fmt.Printf("after reversal:%b\n", reverseBits(n))
	fmt.Printf("after reversal:%b\n -> %d", reverseAllBits(n), reverseAllBits(n))
}

func reverseBits(n int) int {
	rev := 0
	for n > 0 {
		rev <<= 1
		if n&1 != 0 { // last bit is one
			rev = rev ^ 1
		}
		n >>= 1
	}
	return rev
}

func reverseAllBits(n int) int {
	rev := 0
	for i := 0; i < 32; i++ {
		rev <<= 1
		if n&1 != 0 {
			rev = rev ^ 1
		}
		n >>= 1
	}
	return rev
}
