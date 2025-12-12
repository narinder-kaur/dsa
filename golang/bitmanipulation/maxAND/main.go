package main

import "fmt"

func checkBit(pattern int, arr []int, n int) int {
	fmt.Printf("%b\n", pattern, "\t")
	count := 0
	for i := 0; i < n; i++ {
		if (pattern & arr[i]) == pattern {
			count++
		}
	}
	return count
}

// Function for finding maximum and value pair
func maxAND(arr []int, n int) int {
	res := 0
	count := 0

	// iterate over total of 32bits from msb to lsb
	for bit := 31; bit >= 0; bit-- {
		// find the count of element having same pattern as
		// obtained by adding bits on every iteration.
		fmt.Println("\nres\t", res)
		count = checkBit(res|(1<<bit), arr, n)

		// if count >= 2 set particular bit in result
		if count >= 2 {
			res = res | (1 << bit) // this is the pattern we continued
		}

	}

	return res
}

// Driver function
func main() {
	arr := []int{4, 8, 14, 2}
	fmt.Println("Maximum AND Value = ", maxAND(arr, len(arr)))
}
