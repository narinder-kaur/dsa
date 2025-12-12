package main

import "fmt"

func main() {
	fmt.Println(FindLongestSubarraywithGivenSum([]int{5, 2, 3, 0}, 5))
	// fmt.Println(FindLongestSubarraywithEqual1and0([]int{1, 1, 1, 0, 1, 0, 0, 1, 0, 1}))
	// fmt.Println(FindLongestSpanwithEqualSum(
	// 	[]int{1, 0, 0, 0, 1, 0, 1, 1},
	// 	[]int{1, 1, 1, 0, 0, 1, 1, 0}))
}

func FindLongestSubarraywithGivenSum(nums []int, sum int) int {
	res := 0
	m := make(map[int]int)
	presum := 0
	for i := 0; i < len(nums); i++ {
		presum += nums[i]
		if presum == sum {
			res++
		}
		val, exists := m[presum-sum]
		if !exists {
			m[presum] = i
		} else {
			res = max(res, (i - val))
		}
	}
	return res
}

func FindLongestSubarraywithEqual1and0(nums []int) int {
	for i := 0; i < len(nums); i++ {
		if nums[i] == 0 {
			nums[i] = -1
		}
	}
	presum := 0
	result := 0
	m := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		presum += nums[i]
		if presum == 0 {
			result++
		}
		val, exists := m[presum]
		if !exists {
			m[presum] = i
		} else {
			result = max(result, (i - val))
		}
	}
	return result
}

func FindLongestSpanwithEqualSum(nums1 []int, nums2 []int) int {
	nums := []int{}
	for i := 0; i < len(nums1); i++ {
		nums = append(nums, nums1[i]-nums2[i])
	}

	presum := 0
	result := 0
	m := make(map[int]int)
	for i := 0; i < len(nums); i++ {
		presum += nums[i]
		if presum == 0 {
			result++
		}
		val, exists := m[presum]
		if !exists {
			m[presum] = i
		} else {
			result = max(result, (i - val))
		}
	}
	return result

}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
