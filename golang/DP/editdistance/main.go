package main

import "fmt"

func main() {
	s1 := "GOODs"
	s2 := "GOLDen"
	fmt.Println(findEditDistance(s1, s2, len(s1), len(s2)))
	fmt.Println(findEditDistanceDP(s1, s2, len(s1), len(s2)))
}

func findEditDistance(s1, s2 string, m, n int) int {
	if m == 0 {
		return n
	}

	if n == 0 {
		return m
	}
	if s1[m-1] == s2[n-1] {
		return findEditDistance(s1, s2, m-1, n-1)
	}

	return 1 + min(
		findEditDistance(s1, s2, m, n-1),
		findEditDistance(s1, s2, m-1, n),
		findEditDistance(s1, s2, m-1, n-1),
	)
}

func findEditDistanceDP(s1, s2 string, m, n int) int {
	dp := make([][]int, len(s1)+1)
	for i := range len(s1) + 1 {
		dp[i] = make([]int, len(s2)+1)
	}

	for i := range len(s1) + 1 {
		dp[i][0] = i
	}
	for j := range len(s2) + 1 {
		dp[0][j] = j
	}

	for i := 1; i <= len(s1); i++ {
		for j := 1; j <= len(s2); j++ {
			if s1[i-1] == s2[j-1] {
				dp[i][j] = dp[i-1][j-1]
			} else {
				dp[i][j] = 1 + min(
					dp[i][j-1], dp[i-1][j], dp[i-1][j-1],
				)
			}
		}
	}

	return dp[m][n]

}
