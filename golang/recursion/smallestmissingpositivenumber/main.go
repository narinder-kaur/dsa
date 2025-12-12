package main

import "fmt"

func main() {
	fmt.Println(findSmallestMissingPositiveNumber([]int{-3, 2, 1, 4, 5, 7}))

}

func findSmallestMissingPositiveNumber(nums []int) int {
	n := len(nums)
	for i := 1; i < n; i++ {
		for nums[i] >= 1 && nums[i] <= n && i != nums[i]-1 {
			temp := nums[i]
			nums[i] = nums[nums[i]-1]
			nums[temp-1] = temp
		}
	}
	for i := 1; i < n; i++ {
		if i != nums[i-1] {
			return i
		}
	}

	return n + 1
}
