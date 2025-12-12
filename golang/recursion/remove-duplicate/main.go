package main

import "fmt"

func removeDuplicates(nums []int) int {
	j := 1
	for i := 1; i < len(nums); i++ {
		if nums[j-1] != nums[i] {
			nums[j] = nums[i]
			j++
		}
	}
	fmt.Println(nums)
	return j
}

func removeDuplicates2(nums []int) int {
	j := 2
	for i := 2; i < len(nums); i++ {
		if nums[j-2] != nums[i] {
			nums[j] = nums[i]
			j++
		}
	}
	fmt.Println(nums[:j])
	return j
}

func main() {
	fmt.Println(removeDuplicates([]int{1, 2, 2, 3, 5, 6, 6, 7, 9}))
	fmt.Println(removeDuplicates2([]int{1, 2, 2, 2, 2, 3, 3, 3, 3, 5, 6, 6, 7, 9}))
}
