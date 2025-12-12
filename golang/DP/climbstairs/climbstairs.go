// You can edit this code!
// Click here and start typing.
package main

// https://leetcode.com/problems/climbing-stairs/submissions/1799591977/
import (
	"fmt"
)

func main() {
	fmt.Println(climbStairs(4))
}

var cache = make(map[int]int)

func climbStairs(n int) int {
	if n <= 2 {
		return n
	}

	if c, ok := cache[n]; ok {
		return c
	}

	cache[n] = climbStairs(n-1) + climbStairs(n-2)
	return cache[n]
}
