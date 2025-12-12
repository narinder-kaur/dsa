package main

import "fmt"

func main() {
	fmt.Println(IfPowerofTwo(4))
	fmt.Println(IfPowerofTwo(6))
}

func IfPowerofTwo(a int) bool {
	return (a & (a - 1)) == 0
}
