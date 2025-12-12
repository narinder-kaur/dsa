package main

import "fmt"

func main() {
	fmt.Println(printAllPermutations([]int{1, 2, 3}))
}

func printAllPermutations(arr []int) [][]int {
	result := [][]int{}
	recursivePermutations(0, arr, &result)
	return result
}

func recursivePermutations(index int, arr []int, result *[][]int) {
	if index == len(arr) {
		fmt.Println(arr)
		// *result = append(*result, arr)
		return
	}

	for i := index; i <= len(arr)-1; i++ {
		swap(arr, i, index)
		recursivePermutations(index+1, arr, result)
		swap(arr, i, index)
	}
}

func swap(arr []int, a, b int) {
	arr[a], arr[b] = arr[b], arr[a]
}
