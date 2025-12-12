package main

import "fmt"

func main() {
	fmt.Println(findMaxConsecutiveOnes([]int{0, 0, 0, 0}))
}

func findMaxConsecutiveOnes(nums []int) int {
	max := 0
	counter := 0

	for i := 0; i < len(nums); i++ {
		if nums[i] == 0 {
			counter = 0
		} else {
			counter++
			max = maximum(max, counter)
		}
	}
	return max
}

func maximum(a, b int) int {
	if a > b {
		return a
	}
	return b
}
