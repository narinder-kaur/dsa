package main

import (
	"fmt"
	"math"
)

func main() {
	nums := []int{2, 7, 9, 5, 7}
	fmt.Println(rob(nums))
	fmt.Println(rob_noncyclic(nums))
}

func rob_noncyclic(nums []int) int {
	nums1 := nums[0 : len(nums)-1]
	nums2 := nums[1:]
	r1 := f1(len(nums1)-1, nums1)
	r2 := f1(len(nums2)-1, nums2)
	return max(r1, r2)
}
func rob(nums []int) int {
	dp := map[int]int{}
	r1 := f(len(nums)-1, nums, dp)
	r2 := f1(len(nums)-1, nums)
	fmt.Println(r1, r2)
	return r1
}

func f(ind int, money []int, dp map[int]int) int {
	if ind <= 1 {
		return money[ind]
	}
	if ind < 0 {
		return 0
	}

	if val, ok := dp[ind]; ok {
		return val
	}
	l := money[ind] + f(ind-2, money, dp)
	r := 0 + f(ind-1, money, dp)
	dp[ind] = int(math.Max(float64(l), float64(r)))
	return dp[ind]
}

func f1(ind int, money []int) int {
	prev2 := 0
	prev := money[0]
	curi := 0
	for i := 1; i <= ind; i++ {
		l := money[i]
		if i > 1 {
			l += prev2
		}
		r := 0 + prev
		curi = max(l, r)
		prev2 = prev
		prev = curi
	}
	return curi
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
