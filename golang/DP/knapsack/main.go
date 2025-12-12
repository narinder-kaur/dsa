package main

import "fmt"

func main() {
	val := []int{60, 45, 50}
	weight := []int{1, 2, 5}
	max_weight := 6
	fmt.Println(getMaxValue(val, weight, max_weight))
	fmt.Println(recDP(val, weight, max_weight))
}

func getMaxValue(val, weight []int, max_weight int) int {
	return rec(len(val)-1, val, weight, max_weight)
}

func rec(index int, val, weigth []int, max_weight int) int {
	// base cases
	if index < 0 {
		return 0
	}

	if max_weight == 0 {
		return 0
	}

	if max_weight < 0 {
		return 0
	}

	// handle recursion
	// max of include current index and do'nt include current index
	result := 0
	if weigth[index] > max_weight {
		result = rec(index-1, val, weigth, max_weight)
	} else {
		result = max(
			val[index]+
				rec(index-1, val, weigth, max_weight-weigth[index]),
			rec(index-1, val, weigth, max_weight),
		)
	}

	return result

}

func recDP(val, weigth []int, max_weight int) int {
	// base cases
	n := len(val)
	dp := make([][]int, n+1)
	for i := range n + 1 {
		dp[i] = make([]int, max_weight+1)
	}

	for i := 1; i <= n; i++ { // index of each weight
		for j := 1; j <= max_weight; j++ { // variation till total weigth
			if weigth[i-1] > j {
				dp[i][j] = dp[i-1][j]
			} else {
				dp[i][j] = max(val[i-1]+dp[i-1][j-weigth[i-1]], dp[i-1][j])
			}
		}
	}

	return dp[n][max_weight]

}
