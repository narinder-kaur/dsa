package main

import "fmt"

func main() {
	fmt.Println(singleNumber([]int{2, 2, 1, 1, 4, 1, 4, 4, -4, 2}))
}

func singleNumber(nums []int) int {
	ans := int32(0) // In Golang, the 'int' type can have more than 32 bits so we need to make sure we are using only 32-bit integer
	for i := 0; i <= 31; i++ {
		count := 0
		for j := 0; j < len(nums); j++ {
			if ((nums[j] >> i) & 1) == 1 {
				count++
			}
		}
		if count%3 != 0 {
			ans |= (1 << i)
		}
	}

	return int(ans)
}
