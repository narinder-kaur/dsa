package main

import "fmt"

func main() {
	fmt.Println(findMaxDiff([]int{2, 7, 4, 6, 1}))
	fmt.Println(findMaxDiff2([]int{2, 7, 4, 6, 1}))
}

func findMaxDiff(nums []int) int { // large number after smaller
	res := nums[0] - nums[1]
	minimun := nums[0]

	for i := 1; i < len(nums); i++ {
		res = max(res, nums[i]-minimun)
		minimun = min(minimun, nums[i])
	}
	return res
}

func findMaxDiff2(nums []int) int { // where any number can appear anywhere
	res := nums[0] - nums[1]
	minimun := nums[0]
	for j := 0; j < len(nums); j++ {
		for i := j; i < len(nums); i++ {
			res = max(res, nums[i]-minimun)
			minimun = min(minimun, nums[i])
		}
	}
	return res
}
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
