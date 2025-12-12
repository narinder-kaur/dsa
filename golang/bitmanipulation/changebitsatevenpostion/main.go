package main

import "fmt"

func main() {
	fmt.Println(changeBitsAtEvenPosition(70))
}

func changeBitsAtEvenPosition(n int) int {
	fmt.Printf("%b\n", n)
	fmt.Printf("%b %b\n", n-1, n&(n-1))
	number := n
	count := 0
	for n > 0 {
		if count%2 == 0 {
			number = number & (^(1 << count))
		}
		count++
		n <<= 1
	}
	fmt.Printf("%b\n", number)
	return number
}
