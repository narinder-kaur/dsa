package main

import "fmt"

func main() {
	arr := []int{
		-2, -3, 4, -1, -4, 1, 5, -3,
	}
	fmt.Println(findLargestSumSubArray(arr))
}

func findLargestSumSubArray(arr []int) int {
	result := 0
	sum := 0
	for i := range len(arr) - 1 {
		sum += arr[i]
		result = max(result, sum)
		if sum < 0 {
			sum = 0
		}
	}
	return result
}
