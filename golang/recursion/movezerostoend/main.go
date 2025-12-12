package main

import "fmt"

func main() {
	fmt.Println(moveZeroToEnd([]int{1, 0, 2, 3, 0, 0, 4, 0, 5}))
	fmt.Println(moveZeroToEnd2([]int{1, 0, 2, 3, 0, 0, 4, 0, 5}))
}

func moveZeroToEnd2(nums []int) []int {
	j := 0
	for i := 0; i < len(nums); i++ {
		if nums[i] != 0 {
			swap(i, j, nums)
			j++
		}
	}
	return nums
}
func moveZeroToEnd(nums []int) []int {
	i := 0
	for i < len(nums) {
		if nums[i] == 0 {
			ind := findNextNonZero(i, nums)
			if ind != i {
				swap(ind, i, nums)
			}
		}
		i++
	}
	return nums
}

func findNextNonZero(index int, nums []int) int {
	var i = 0
	for i = index; i < len(nums)-1; i++ {
		if nums[i] != 0 {
			return i
		}
	}
	return i
}

func swap(a, b int, nums []int) {
	nums[a], nums[b] = nums[b], nums[a]
}
