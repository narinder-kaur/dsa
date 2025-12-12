package main

import "fmt"

func main() {
	printMatrixinSnakePattern([][]int{
		{1, 2, 3},
		{2, 4, 6},
		{5, 2, 4},
	})
	printMatrix([][]int{
		{1, 2, 3},
		{2, 4, 6},
		{5, 2, 4},
	})
}

func printMatrixinSnakePattern(mat [][]int) {
	for i := 0; i < len(mat); i++ {
		fmt.Print("[")
		if i%2 == 1 {
			for j := len(mat[0]) - 1; j >= 0; j-- {
				fmt.Printf("%d ", mat[i][j])
			}
		} else {
			for j := 0; j < len(mat[0]); j++ {
				fmt.Printf("%d ", mat[i][j])
			}
		}

		fmt.Print("]\n")
	}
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
