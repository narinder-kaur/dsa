package main

import "fmt"

func main() {
	n := 3
	exp := 2
	ans := 1
	pow := 1 * n
	for exp > 0 {
		if exp%2 == 1 {
			ans = ans * pow
		}
		pow = pow * pow
		exp = exp >> 1
	}
	fmt.Println(ans)

}
