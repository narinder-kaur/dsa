package main

import "fmt"

func main() {
	printboundaryMatrix([][]int{
		{1, 2, 3},
		{2, 4, 6},
		{5, 2, 4},
	})

	printboundaryMatrix([][]int{
		{1, 2, 3, 8},
		{2, 4, 6, 6},
		{5, 2, 4, 7},
	})
}

func printboundaryMatrix(nums [][]int) {
	rows := len(nums)
	columns := len(nums[0])

	if rows == 1 {
		for i := 0; i < columns; i++ {
			fmt.Print(nums[0][i])
		}
	} else if columns == 1 {
		for i := 0; i < rows; i++ {
			fmt.Print(nums[i][0])
		}
	} else {
		for i := 0; i < columns; i++ {
			fmt.Print(nums[0][i])
		}
		for i := 1; i < rows; i++ {
			fmt.Print(nums[i][columns-1])
		}
		for i := columns - 2; i >= 0; i-- {
			fmt.Print(nums[rows-1][i])
		}
		for i := rows - 2; i >= 1; i-- {
			fmt.Print(nums[i][0])
		}
	}
}
