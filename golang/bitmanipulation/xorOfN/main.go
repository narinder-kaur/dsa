package main

import "fmt"

func main() {
	N := 6
	rem := N % 4
	fmt.Println(func(rem int) int {
		switch rem {
		case 0:
			return N
		case 1:
			return 1
		case 2:
			return N + 1
		case 3:
			return 0
		}
		return 0
	}(rem))
}
