package main

import "fmt"

func main() {
	fmt.Println(josephus(5, 3))
}

func josephus(n, k int) int {
	return rec(n, k)
}

func rec(n, k int) int {
	if n == 1 {
		return 0
	}

	return (rec(n-1, k) + k) % n
}
