package main

import "fmt"

func main() {
	arr := []int{2, 3, 6, 7, 1}
	sum := 7
	// fmt.Println(FindSubsetWithGivenSum(arr, sum))
	fmt.Println(FindNonUniqueSubsetWithGivenSum(arr, sum))
}

func FindSubsetWithGivenSum(arr []int, sum int) [][]int {
	result := [][]int{}
	makeSubsetsWithGivenSum(0, []int{}, arr, sum, 0, &result)
	return result
}

func FindNonUniqueSubsetWithGivenSum(arr []int, sum int) [][]int {
	result := [][]int{}
	makeNonUniqueSubsetsWithGivenSum(0, []int{}, arr, sum, &result)
	return result
}

func makeNonUniqueSubsetsWithGivenSum(index int, currentArr, arr []int, sum int, result *[][]int) {
	if index >= len(arr)-1 {
		if sum == 0 {
			*result = append(*result, currentArr)
			fmt.Println(currentArr)
		}
		return
	}

	makeNonUniqueSubsetsWithGivenSum(index+1, currentArr, arr, sum, result)
	if arr[index] <= sum {
		currentArr = append(currentArr, arr[index])
		makeNonUniqueSubsetsWithGivenSum((index), currentArr, arr, sum-arr[index], result)
		// currentArr = currentArr[:len(currentArr)-1]
	}
}

func makeSubsetsWithGivenSum(index int, newarr, arr []int, requiredSum, currentSum int, result *[][]int) {
	if index >= len(arr) {
		if currentSum == requiredSum {
			fmt.Println(newarr)
			*result = append(*result, newarr)
		}
		return
	}
	makeSubsetsWithGivenSum(index+1, newarr, arr, requiredSum, currentSum, result)

	newarr = append(newarr, arr[index])
	makeSubsetsWithGivenSum(index+1, newarr, arr, requiredSum, currentSum+arr[index], result)
}
