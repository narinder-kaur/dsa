package main

import "fmt"

func main() {
	fmt.Println(findMostSignificantBit(9))
}

func findMostSignificantBit(n int) int {
	return 1 << findLog(n)
}

func findLog(a int) int {
	count := 0
	for {
		a = a >> 1
		if a > 0 {
			count++
		} else {
			break
		}
	}
	return count
}
