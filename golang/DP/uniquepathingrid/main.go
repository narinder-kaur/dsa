package main

import "fmt"

func main() {
	grid := [][]int{
		{0, 1, 0},
		{0, 0, 0},
		{0, 0, 0},
		// {0, 0, 0},
	}
	fmt.Println(findUniquePathToGrid(grid))
	fmt.Println(findUniquePathToGridDP(grid))
}

func findUniquePathToGrid(grid [][]int) int {
	return findUniquePaths(0, 0, len(grid), len(grid[0]), grid)
}

func findUniquePathToGridDP(grid [][]int) int {
	dp := make([][]int, len(grid)+1)
	for i := range len(grid) + 1 {
		dp[i] = make([]int, len(grid[0])+1)
	}
	if grid[0][0] == 0 {
		dp[0][0] = 1
	}

	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			if grid[i][j] == 1 {
				dp[i][j] = 0
			} else {
				if i > 0 {
					dp[i][j] += dp[i-1][j]
				}
				if j > 0 {
					dp[i][j] += dp[i][j-1]
				}
			}
		}
	}

	return dp[len(grid)-1][len(grid[0])-1]
}

func findUniquePaths(i, j int, r, c int, grid [][]int) int {

	if i == r || j == c {
		return 0
	}

	if grid[i][j] == 1 {
		return 0
	}

	if i == r-1 && j == c-1 {
		return 1
	}
	return findUniquePaths(i, j+1, r, c, grid) + findUniquePaths(i+1, j, r, c, grid)
}
