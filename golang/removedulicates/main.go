package main

import "fmt"

func main() {
	fmt.Println(removeDuplicates([]int{1, 1, 1, 2, 3, 4}))
}

func removeDuplicates(nums []int) int {
	length := len(nums)
	if length < 3 {
		return length
	}
	i, j := 2, 2
	for ; i < length; i++ {
		if nums[i] != nums[j-2] {
			nums[j] = nums[i]
			j = j + 1
		}

	}
	return j
}
