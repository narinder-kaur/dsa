package main

import "fmt"

func main() {

	fmt.Println(FirstRightSetBitPosition(15))
	fmt.Println(FirstRightSetBitNumber(15))
}

func FirstRightSetBitPosition(n int) int {
	fmt.Printf("%b\n", n)
	pos := 0
	found := false
	for ; n > 0; pos++ {
		if n&(1<<pos) != 0 {
			found = true
			break
		}
	}
	if found {
		return pos
	}
	return -1
}

func FirstRightSetBitNumber(n int) int {
	return n & -(n - 1)
}
