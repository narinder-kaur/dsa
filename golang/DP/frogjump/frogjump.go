// You can edit this code!
// Click here and start typing.
package main

import (
	"fmt"
	"math"
)

func main() {
	energy := []float64{10, 30, 30, 50, 70, 10}
	fmt.Println(findMinEnergy(len(energy)-1, energy))
	fmt.Println(findMinEnergyTab_(len(energy)-1, energy))
}

var cache = map[int]float64{}

func findMinEnergy(n int, e []float64) float64 {
	if n < 1 {
		return 0.0
	}

	if energy, ok := cache[n]; ok {
		return energy
	}

	energyL := findMinEnergy(n-1, e) + math.Abs(e[n-1]-e[n])
	energyR := 99999999.0
	if n > 1 {
		energyR = findMinEnergy(n-2, e) + math.Abs(e[n-2]-e[n])
	}
	cache[n] = math.Min(energyL, energyR)
	return cache[n]
}

func findMinEnergyTab(n int, e []float64) float64 {
	var cacheTab = map[int]float64{
		0: 0.0,
	}
	for i := 1; i <= n; i++ {
		energyL := cacheTab[i-1] + math.Abs(e[i-1]-e[i])
		energyR := 99999.0
		if i > 1 {
			energyR = cacheTab[i-2] + math.Abs(e[i-2]-e[i])
		}
		cacheTab[i] = math.Min(energyL, energyR)

	}
	return cacheTab[n]
}

func findMinEnergyTab_(n int, e []float64) float64 {
	prev2 := 0.0
	prev := 0.0
	current := 0.0
	for i := 1; i <= n; i++ {
		energyL := prev + math.Abs(e[i-1]-e[i])
		energyR := 99999.0
		if i > 1 {
			energyR = prev2 + math.Abs(e[i-2]-e[i])
		}

		current = math.Min(energyL, energyR)
		prev2 = prev
		prev = current
	}
	return current
}
