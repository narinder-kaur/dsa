package main

import "fmt"

func main() {
	input := []int{
		2, 3, 5,
	}

	sum := 5
	fmt.Print(findTotalPermutations(input, sum))
}

func findTotalPermutations(input []int, sum int) int {
	return f(len(input)-1, input, sum)
}

func f(n int, input []int, sum int) int {
	//base case
	if sum == 0 {
		return 1
	}

	if n < 0 || sum < 0 {
		return 0
	}

	// recursions

	countPick := f(n, input, sum-input[n])
	countNotPick := f(n-1, input, sum)

	return countNotPick + countPick
}
