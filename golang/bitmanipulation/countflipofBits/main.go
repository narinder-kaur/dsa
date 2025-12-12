package main

import "fmt"

// You are given two numbers A and B.
// The task is to count the number of bits needed to be flipped
// to convert A to B.
func main() {
	fmt.Println(countBitsFlip(10, 20))
}

func countBitsFlip(a, b int) int {
	counter := 0
	for a != 0 || b != 0 {
		if ((a & 1) ^ (b & 1)) == 1 {
			counter++
		}
		a = a >> 1
		b = b >> 1
	}
	return counter

}
