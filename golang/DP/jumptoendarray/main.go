package main

import "fmt"

//https://leetcode.com/problems/jump-game-ii/

func main() {
	fmt.Println(jump([]int{1, 2}))
}

func jump(nums []int) int {
	var mem = map[int]int{}
	result := rJump(0, nums, mem)

	return result

}

func rJump(i int, nums []int, mem map[int]int) int {
	if i >= len(nums)-1 {
		return 0
	}
	if _, ok := mem[i]; ok {
		return mem[i]
	}

	var result = 99999
	for j := i + 1; j <= i+nums[i]; j++ {
		jumps := rJump(j, nums, mem)

		result = min(result, jumps+1)

	}

	mem[i] = result
	return result
}
