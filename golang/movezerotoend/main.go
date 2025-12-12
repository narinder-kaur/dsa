package main

import "fmt"

func main() {
	fmt.Println(moveZeroToEnd([]int{1, 2, 0, 4, 3, 0, 5, 0}))
	fmt.Println(moveZeroToEnd([]int{3, 5, 0, 0, 4}))
}

func moveZeroToEnd(arr []int) []int {
	j := 0
	for i := 0; i < len(arr); i++ {
		if arr[i] != 0 {
			arr[j] = arr[i]
			j++
		}
	}

	for i := j; i < len(arr); i++ {
		arr[i] = 0
	} //
	return arr
}
