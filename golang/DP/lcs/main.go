package main

import (
	"fmt"
)

var memo map[[2]int]int = make(map[[2]int]int)

func main() {
	s1 := "axcfv"
	s2 := "axcv"
	fmt.Println(findLCS(s1, s2))
}

func findLCS(s1, s2 string) (int, int) {
	result := LCSrecursive(s1, s2, len(s1)-1, len(s2)-1)
	result2 := LCSTabulation(s1, s2, len(s1), len(s2))
	return result, result2
}

func LCSTabulation(s1, s2 string, m, n int) int {

	tab := make([][]int, m+1)
	for i := range m + 1 {
		tab[i] = make([]int, n+1)
	}
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if s1[i-1] == s2[j-1] {
				tab[i][j] = 1 + tab[i-1][j-1]
			} else {
				tab[i][j] = max(tab[i-1][j], tab[i][j-1])
			}
		}
	}

	return tab[m][n]

}

func LCSrecursive(s1, s2 string, m, n int) int {
	key := [2]int{m, n}
	if _, exists := memo[key]; exists {
		return memo[key]
	}
	if n < 0 || m < 0 {
		memo[key] = 0
	} else if s1[m] == s2[n] {
		memo[key] = 1 + LCSrecursive(s1, s2, m-1, n-1)

	} else {
		memo[key] = max(
			LCSrecursive(s1, s2, m-1, n),
			LCSrecursive(s1, s2, m, n-1),
		)
	}
	return memo[key]
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
