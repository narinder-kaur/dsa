package main

import (
	"fmt"
	"math"
)

func main() {
	arr := []int{3, 4, 1, 2, 2, 3, 1, 2}
	fmt.Println(findMinimumJumps(arr))
}

func findMinimumJumps(arr []int) int {
	return rec(arr, len(arr)-1)
}

func rec(arr []int, index int) int {
	if index == 0 {
		return 0
	}
	result := math.MaxInt
	for i := 0; i <= index-1; i++ {
		if i+arr[i] >= index {
			sub_result := rec(arr, i)
			if sub_result != math.MaxInt {
				result = min(result, sub_result+1)
			}
		}
	}

	return result
}
