package main

import "fmt"

func main() {
	input := points{
		{1, 3, 5},
		{1, 3, 5},
		{1, 3, 5},
		{1, 3, 5},
		{7, 3, 5},
	}
	fmt.Println(ninjaTraining(len(input), input))
	fmt.Println(ninjaTrainingM(len(input), input))
	fmt.Println(ninjaTrainingT(len(input), input))
}

type points [][4]int

func ninjaTraining(n int, points points) int {
	return f(n-1, 3, points)
}
func ninjaTrainingM(n int, points points) int {
	dp := make(map[int]map[int]int)
	return fM(n-1, 3, points, dp)
}

func ninjaTrainingT(n int, points points) int {
	return fT(n-1, points)
}

func fT(day int, points points) int {
	dp := map[int]map[int]int{
		0: {},
	}
	dp[0][0] = max(points[0][1], points[0][2])
	dp[0][1] = max(points[0][0], points[0][2])
	dp[0][2] = max(points[0][1], points[0][0])
	dp[0][3] = max(points[0][0], max(points[0][1], points[0][2]))

	for i := 1; i <= day; i++ {
		for last := 0; last < 4; last++ {
			if _, ok := dp[i]; ok {
				dp[i][last] = 0
			} else {
				dp[i] = map[int]int{last: 0}
			}
			for task := 0; task < 3; task++ {
				if task != last {
					dp[i][last] = max(dp[i][last], (points[i][task] + dp[i-1][task]))
				}
			}
		}
	}
	return dp[day][3]
}
func fM(day, last int, points points, dp map[int]map[int]int) int {

	// base case
	if day == 0 {
		max0 := 0

		for i := 0; i < 3; i++ {
			if i != last {
				max0 = max(max0, points[0][i])
			}
		}
		return max0
	}

	if dp[day][last] != 0 {
		return dp[day][last]
	}
	// recursion
	max1 := 0
	for i := 0; i < 3; i++ {
		if i != last {
			max1 = max(max1, (points[day][i] + fM(day-1, i, points, dp)))
		}
	}
	if _, ok := dp[day]; ok {
		dp[day][last] = max1
	} else {
		dp[day] = map[int]int{last: max1}
	}

	return dp[day][last]
}

func f(day, last int, points points) int {

	// base case
	if day == 0 {
		max0 := 0

		for i := 0; i < 3; i++ {
			if i != last {
				max0 = max(max0, points[0][i])
			}
		}
		return max0
	}
	// recursion
	max1 := 0
	for i := 0; i < 3; i++ {
		if i != last {
			max1 = max(max1, (points[day][i] + f(day-1, i, points)))
		}
	}

	return max1
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
