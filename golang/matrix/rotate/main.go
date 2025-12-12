package main

import "fmt"

func main() {
	mat := [][]int{
		{1, 2, 3, 4},
		{2, 3, 4, 2},
		{3, 3, 5, 8},
		{6, 1, 9, 7},
	}
	// rotateAntiClockWiseBy90(mat)
	rotateClockWiseBy90(mat)
}

// {1, 2, 3},
// {2, 7, 2},
// {3, 5, 8}

// {8,5,3},
// {2,7,2},
// {3,2,1}

func rotateAntiClockWiseBy90(nums [][]int) [][]int {
	rows := len(nums)
	colums := len(nums[0])

	transpose(nums, rows, colums)
	printMatrix(nums)
	for i := 0; i < rows/2; i++ {
		nums[i], nums[rows-i-1] = nums[rows-i-1], nums[i]
	}
	printMatrix(nums)
	return nums
}

func printMatrix(mat [][]int) {
	for i := 0; i < len(mat); i++ {
		fmt.Print("[")
		for j := 0; j < len(mat[0]); j++ {
			fmt.Printf("%d ", mat[i][j])
		}
		fmt.Print("]\n")
	}
}

func transpose(nums [][]int, rows, columns int) {
	for i := 0; i < rows; i++ {
		for j := i + 1; j < columns; j++ {
			nums[i][j], nums[j][i] = nums[j][i], nums[i][j]
		}
	}

}

func rotateClockWiseBy90(nums [][]int) [][]int {
	rows := len(nums)
	columns := len(nums[0])

	transpose(nums, rows, columns)
	// printMatrix(nums)
	for i := 0; i < rows; i++ {
		for j := 0; j < columns/2; j++ {
			nums[i][j], nums[i][columns-j-1] = nums[i][columns-j-1], nums[i][j]
		}
	}
	printMatrix(nums)
	return nums
}
