package main

import "fmt"

func main() {
	mat := [][]int{
		{1, 2, 3},
		{2, 4, 6},
		{5, 2, 4},
	}
	printMatrix(mat)
	Transpose(mat)
	printMatrix(mat)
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
func Transpose(mat [][]int) [][]int {
	for i := 0; i < len(mat); i++ {
		for j := i + 1; j < len(mat[0]); j++ {
			mat[i][j], mat[j][i] = mat[j][i], mat[i][j]
		}
	}
	return mat
}
