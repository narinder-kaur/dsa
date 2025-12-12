package main

import "fmt"

func main() {
	fmt.Println(leftRotateByD([]int{1, 2, 4, 5, 7}, 3))
	fmt.Println(rightRotateByD([]int{1, 2, 4, 5, 7}, 3))
}

func leftRotateByD(nums []int, d int) []int {
	n := len(nums)
	reverse(0, d-1, nums)
	reverse(d, n-1, nums)
	reverse(0, n-1, nums)
	return nums
}

func rightRotateByD(nums []int, d int) []int {
	n := len(nums)
	reverse(n-d, n-1, nums)
	reverse(0, n-d-1, nums)
	reverse(0, n-1, nums)
	return nums
}

func reverse(l, r int, nums []int) {
	for l < r {
		nums[l], nums[r] = nums[r], nums[l]
		l++
		r--
	}
}
