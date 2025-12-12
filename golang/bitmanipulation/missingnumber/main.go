package main

import "fmt"

func main() {

	a := []int{1, 2, 4, 5, 6}
	n := len(a)
	number := 0
	for i := 0; i < n-1; i++ {
		number = number ^ a[i]
	}
	for i := 1; i <= n; i++ {
		number = number ^ i
	}

	fmt.Printf("missing number is %d", number)
}
