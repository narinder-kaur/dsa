package main

import "fmt"

func main() {
	fmt.Println(rotateArr([]int{1, 2, 3, 4, 5}, 3))
}

func rotateArr(arr []int, d int) []int {
	n := len(arr)
	d = d % n
	cycles := gcd(n, d)
	for i := 0; i < cycles; i++ {
		j := i
		firstElement := arr[i]
		nextIndex := 0

		for {
			nextIndex = (j + d) % n
			if nextIndex == i {
				break
			}
			arr[j] = arr[nextIndex]
			j = nextIndex
		}
		arr[j] = firstElement
	}
	return arr
}

func gcd(a, b int) int {
	if b == 0 {
		return a
	}
	return gcd(b, a%b)
}
