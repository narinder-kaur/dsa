package main

import (
	"fmt"
	"math"
)

func main() {
	coins := []int{9, 6, 5, 1}
	sum := 11
	fmt.Println(findMinimumNumberOfCoins(coins, sum))
	fmt.Println(findMinimumNumberOfCoinsDP(coins, sum))
}

func findMinimumNumberOfCoins(coins []int, sum int) int {

	return dfs(coins, sum)
}

func dfs(coins []int, targetSum int) int {
	if targetSum == 0 {
		return 0
	}

	result := math.MaxInt32

	for i := 0; i < len(coins); i++ {
		if coins[i] <= targetSum {
			res := dfs(coins, targetSum-coins[i])
			if res != math.MaxInt32 {
				result = min(result, res+1)
			}
		}
	}
	return result
}
func findMinimumNumberOfCoinsDP(coins []int, targetSum int) int {
	dp := make([]int, targetSum+1)
	for i := 1; i < targetSum+1; i++ {
		dp[i] = math.MaxInt
	}
	for i := 1; i <= targetSum; i++ {
		for j := 0; j < len(coins); j++ {
			if coins[j] <= i {
				sub_result := dp[i-coins[j]]
				if sub_result != math.MaxInt {
					dp[i] = min(dp[i], sub_result+1)
				}
			}
		}
	}
	return dp[targetSum]
}
