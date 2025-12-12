package main

import "fmt"

func main() {
	fmt.Println(nextPermutation([]int{1, 1, 2, 5}))
}

func nextPermutation(nums []int) []int {
	l := len(nums)
	if l <= 1 {
		return nums
	}
	i := l - 2
	for i >= 0 && nums[i] >= nums[i+1] {
		i--
	}

	if i >= 0 {
		j := l - 1
		for nums[j] <= nums[i] {
			j--
		}
		swap(nums, i, j)
	}
	reverse(nums, i+1, l-1)
	return nums
}

func swap(nums []int, i, j int) {
	nums[i], nums[j] = nums[j], nums[i]
}

func reverse(nums []int, start, end int) {
	for start < end {
		swap(nums, start, end)
		start++
		end--
	}
}
