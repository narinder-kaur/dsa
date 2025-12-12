package main

import (
	"fmt"
	"math"
)

func main() {
	coins := []int{1, 2, 3}
	sum := 4
	fmt.Println(findCoinChange(coins, len(coins), sum))
	fmt.Println(countWaysDp(coins, sum))
	out := findCoinChangeLeast(coins, sum)
	if out == math.MaxInt32 {
		fmt.Println(-1)
	} else {
		fmt.Println(out)
	}

}

func countWaysDp(coins []int, sum int) int {
	dp := make([][]int, len(coins)+1)
	for i := range len(coins) + 1 {
		dp[i] = make([]int, sum+1)
	}
	for i := 0; i <= len(coins); i++ {
		dp[i][0] = 1
	}
	for i := 1; i <= len(coins); i++ {
		for j := 1; j <= sum; j++ {
			dp[i][j] = dp[i-1][j]
			if coins[i-1] <= j {
				dp[i][j] += dp[i][j-coins[i-1]]
			}
		}
	}
	return dp[len(coins)][sum]
}

func findCoinChange(coins []int, n, sum int) int {

	if sum == 0 {
		return 1
	}
	if sum < 0 {
		return 0
	}
	if n == 0 {
		return 0
	}

	return findCoinChange(coins, n, sum-coins[n-1]) + findCoinChange(coins, n-1, sum)

}

func findCoinChange2(coins []int, coin int, sum int) int {
	n := len(coins)
	if sum == 0 {
		fmt.Println(coin)
		return 1
	}
	if sum < 0 {
		return 0
	}
	if n == 0 {
		return 0
	}

	return findCoinChange2(coins, coins[n-1], sum-coins[n-1]) + findCoinChange2(coins[0:n-1], 0, sum)

}

func findCoinChangeLeast(coins []int, sum int) int {
	if sum == 0 {
		return 0
	}
	if sum < 0 {
		return math.MaxInt32
	}
	numOfCoins := math.MaxInt32
	for _, coin := range coins {
		if coin <= sum {
			numOfCoins = min(numOfCoins, 1+findCoinChangeLeast(coins, sum-coin))
		}
	}

	return numOfCoins
}
