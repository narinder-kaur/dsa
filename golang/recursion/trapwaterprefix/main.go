package main

import "fmt"

func main() {
	fmt.Println(trapMax([]int{3, 0, 1, 0, 4, 0, 2}))
	fmt.Println(trapSum([]int{3, 0, 1, 0, 4, 0, 2}))
	fmt.Println(trapMax([]int{1, 8, 6, 2, 5, 4, 8, 3, 7}))
}

func trapSum(height []int) int {
	n := len(height)
	left := map[int]int{0: height[0]}
	right := map[int]int{n - 1: height[n-1]}
	sum := 0

	for i := 1; i < n; i++ {
		left[i] = max(left[i-1], height[i])
	}
	for j := n - 2; j >= 0; j-- {
		right[j] = max(right[j+1], height[j])
	}

	for i := 0; i <= n-1; i++ {
		sum += min(left[i], right[i]) - height[i]
	}

	return sum

}

func trapMax(height []int) int {
	n := len(height)
	left := map[int]int{0: height[0]}
	right := map[int]int{n - 1: height[n-1]}
	sum := 0
	maxWater := 0
	for i := 1; i < n; i++ {
		left[i] = max(left[i-1], height[i])
	}
	for j := n - 2; j >= 0; j-- {
		right[j] = max(right[j+1], height[j])
	}

	for i := 0; i <= n-1; i++ {
		currentsum := min(left[i], right[i]) - height[i]
		if currentsum == 0 {
			sum = 0
		} else {
			sum += currentsum
		}
		maxWater = max(maxWater, sum)
	}

	return maxWater

}

// Function to find the maximum amount of water that can be trapped
func maxWater2(arr []int) int {
	var left = 1
	var right = len(arr) - 2

	// lMax : Maximum in subarray arr[0..left-1]
	// rMax : Maximum in subarray arr[right+1..n-1]
	var lMax = arr[left-1]
	var rMax = arr[right+1]

	var res = 0
	for left <= right {

		// If rMax is smaller, then we can decide the amount of water for arr[right]
		if rMax <= lMax {

			// Add the water for arr[right]
			res += max(0, rMax-arr[right])

			// Update right max
			rMax = max(rMax, arr[right])

			// Update right pointer as we have decided the amount of water for this
			right -= 1
		} else {
			// Add the water for arr[left]
			res += max(0, lMax-arr[left])

			// Update left max
			lMax = max(lMax, arr[left])

			// Update left pointer as we have decided water for this
			left += 1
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
	if a > b {
		return b
	}
	return a
}
