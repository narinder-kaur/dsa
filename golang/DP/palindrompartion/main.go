package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println(findMinPalindromePartition("geeks"))
}

func findMinPalindromePartition(str string) int {
	return rec(str, 0, len(str)-1)
}

func rec(str string, i, j int) int {
	if isPalindrom(str, i, j) {
		return 0
	}
	res := math.MaxInt
	for k := i; k < j; k++ {
		res = min(res, rec(str, i, k)+rec(str, k+1, j)+1)
	}
	return res
}

func isPalindrom(str string, i, j int) bool {
	result := false
	for i <= j {
		if str[i] == str[j] {
			result = true
		} else {
			result = false
			break
		}
		i++
		j--
	}
	return result
}
