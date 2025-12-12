package main

import "fmt"

func main() {
	fmt.Println(findLongestEvenOddSubArray([]int{20, 12}))

}

func findLongestEvenOddSubArray(nums []int) int {
	n := len(nums)
	count := 1
	max := 1
	for i := 1; i < n; i++ {
		ithResult := nums[i] & 1
		lastResult := nums[i-1] & 1
		if (ithResult != 0 && lastResult == 0) || (ithResult == 0 && lastResult != 0) {
			count++
			max = maximum(max, count)
		} else {
			count = 1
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
