package main

import "fmt"

// https://leetcode.com/problems/container-with-most-water/description/
func main() {
	fmt.Println(maxArea([]int{8, 7, 2, 1}))
}

func maxArea(height []int) int {
	i, j := 0, len(height)-1
	max_area := 0
	for j > i {
		max_area = max(max_area, findArea(i, j, height))
		if height[i] < height[j] {
			i = i + 1
		} else {
			j = j - 1
		}
	}
	return max_area
}

func findArea(i, j int, height []int) int {
	return (j - i) * (min(height[i], height[j]))
}
func max(i, j int) int {
	if i > j {
		return i
	}
	return j
}
func min(i, j int) int {
	if i > j {
		return j
	}
	return i
}
