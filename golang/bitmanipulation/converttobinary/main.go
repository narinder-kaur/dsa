package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println(convertToBinary(2))
}
func convertToBinary(num int) string {
	binary := ""
	for num != 0 {
		binary = strconv.Itoa(num%2) + binary
		num = num / 2
	}
	return binary
}
