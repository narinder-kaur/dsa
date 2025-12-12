package main

import "fmt"
import "math"

func main() {
	stations := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(MinimizeMaxDistanceBetweenStations(stations, 10))
}

func MinimizeMaxDistanceBetweenStations(stations []int, newStations int) float64 {
	diff := math.Pow(10, -6)
	low, high := float64(0), findMax(stations)

	for (high - low) > diff {
		mid := float64((high + low) / float64(2))
		if countOfPossibleGasStations(stations, mid) > newStations {
			low = mid
		} else {
			high = mid
		}

	}

	return high

}

func findMax(stations []int) float64 {
	max := stations[0]
	for i := 1; i < len(stations)-1; i++ {
		if stations[i] > max {
			max = stations[i]
		}
	}
	return float64(max)
}

func countOfPossibleGasStations(arr []int, dist float64) int {
	count := 0
	for i := 0; i < len(arr)-1; i++ {
		number := float64(arr[i+1]-arr[i]) / dist
		if float64(arr[i+1]-arr[i])/dist == number*dist {
			number--
		}
		count = count + int(number)
	}
	return count
}
