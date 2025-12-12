package main

import "fmt"

func main() {
	fmt.Println(addBinary("11", "1"))
}

func addBinary(a string, b string) string {

	m := len(a)
	n := len(b)

	if n > m {
		return addBinary(b, a)
	}
	carry := 0
	sum := 0
	bIdx := n - 1
	bit := 0
	result := ""
	for i := m - 1; i >= 0; i-- {
		sum = carry + getInteger(string(a[i]))
		if bIdx >= 0 && string(b[bIdx]) != "" {
			sum += getInteger(string(b[bIdx]))
			bIdx--
		}

		bit = sum % 2
		carry = sum / 2
		result = getString(bit) + result
	}

	if carry == 1 {
		result = "1" + result
	}

	return result

}

func getInteger(a string) int {
	if a == "1" {
		return 1
	}
	return 0
}

func getString(a int) string {
	if a == 1 {
		return "1"
	}
	return "0"
}
