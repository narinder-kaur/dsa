package main

import (
	"fmt"
)

func main() {
	fmt.Println(printSpiral([][]int{
		{1, 2, 3, 5, 8, 4, 7},
		{4, 7, 8, 9, 1, 3, 5},
		{9, 1, 4, 0, 8, 2, 3},
		{8, 9, 1, 4, 0, 8, 2},
		{4, 1, 2, 9, 1, 8, 2},
	}))
}

func printSpiral(nums [][]int) []int {
	rows := len(nums)
	columns := len(nums[0])
	result := []int{}
	if rows == 1 {
		for i := 0; i < columns; i++ {
			// fmt.Print(nums[0][i])
			result = append(result, nums[0][i])
		}
	} else if columns == 1 {
		for i := 0; i < rows; i++ {
			// fmt.Print(nums[i][0])
			result = append(result, nums[i][0])
		}
	} else {
		rowstart, colstart := 0, 0
		rowend := len(nums) - 1
		colend := len(nums[0]) - 1
		for (rowstart <= rowend) && (colstart <= colend) {
			result = append(result, printboundaryMatrix(nums, rowstart, colstart, rowend, colend)...)
			rowstart += 1
			rowend -= 1
			colstart += 1
			colend -= 1
		}
	}
	return result
}

func printboundaryMatrix(nums [][]int, rowstart, columnstart int, rowend, columnendt int) []int {
	result := []int{}
	for i := columnstart; i <= columnendt; i++ {
		// fmt.Print(nums[rowstart][i])
		result = append(result, nums[rowstart][i])
	}
	for i := rowstart + 1; i <= rowend; i++ {
		// fmt.Print(nums[i][columnendt])
		result = append(result, nums[i][columnendt])

	}
	if rowend != rowstart {
		for i := columnendt - 1; i >= columnstart; i-- {
			// fmt.Print(nums[rowend][i])
			result = append(result, nums[rowend][i])
		}
	}
	if columnendt != columnstart {
		for i := rowend - 1; i > rowstart; i-- {
			// fmt.Print(nums[i][columnstart])
			result = append(result, nums[i][columnstart])
		}
	}
	return result
}
