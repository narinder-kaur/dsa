package main

import "fmt"
import "sort"

func main() {
	rides := [][]int{
		{2, 5, 5},
		{1, 5, 3},
	}

	fmt.Println(findMaxEarning(rides))
}

func findMaxEarning(rides [][]int) int {
	sort.Slice(rides, func(i, j int) bool {
		if rides[i][0] != rides[j][0] {
			return rides[i][0] < rides[j][0]
		} else if rides[i][1] != rides[j][1] {
			return rides[i][0] < rides[j][1]
		} else {
			return rides[i][2] < rides[j][2]
		}
	})
	return dfs(0, rides)
}

func dfs(index int, rides [][]int) int {
	if index >= len(rides) {
		return 0
	}
	nextPoint := findNext(rides, index+1, rides[index][1])
	return max(dfs(index+1, rides), dfs(nextPoint, rides)+rides[index][1]-rides[index][0]+rides[index][2])
}

func findNext(rides [][]int, start, previousRideEndPoint int) int {
	end := len(rides)
	for start < end {
		mid := (start + end) / 2
		if rides[mid][0] >= previousRideEndPoint {
			end = mid
		} else {
			start = mid + 1
		}
	}
	return end
}
