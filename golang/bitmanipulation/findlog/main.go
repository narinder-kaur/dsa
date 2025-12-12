package main

import "fmt"

func main() {
	fmt.Println(findLog(18))
	fmt.Println(findMostSignificantBit(18))
}

func findLog(num int) int {
	count := 0
	for {
		num = num >> 1
		// fmt.Println(num)
		if num > 0 {
			count++
		} else {
			break
		}

	}
	return count
}

func findMostSignificantBit(n int) int {
	return 1 << findLog(n)
}
