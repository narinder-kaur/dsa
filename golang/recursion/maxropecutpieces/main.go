package main

import "fmt"

func main() {
	fmt.Println(maxRopePieces(23, 2, 5, 3))

}

func maxRopePieces(ropelength int, a, b, c int) int {
	if ropelength == 0 {
		return 0
	}
	if ropelength < 0 {
		return -1
	}

	res := max(max(maxRopePieces(ropelength-a, a, b, c),
		maxRopePieces(ropelength-b, a, b, c)),
		maxRopePieces(ropelength-c, a, b, c))
	if res == -1 {
		return -1
	}
	return res + 1
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
