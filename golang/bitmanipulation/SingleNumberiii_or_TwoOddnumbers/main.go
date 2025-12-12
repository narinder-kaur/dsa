package main

import (
	"fmt"
)

func main() {
	// fmt.Println(FindOddMissingNumber([]int{3, 4, 3, 4, 5, 4, 4, 6, 7, 7}))
	// fmt.Println(singleNumber([]int{3, 4, 3, 4, 5, 4, 4, 6, 7, 7}))
	fmt.Println(singleNumber([]int{
		43772400, 43772400,
		1674008457, 1674008457,
		448610617, 448610617,
		1779561093, 1779561093,
		124075538, 124075538,
		49040018, 49040018,
		612881857, 612881857,
		390719949, 390719949,
		-359290212, -359290212,
		-812493625, -812493625,
		124732, 124732,
		-1361696369, -1361696369,
		2078552599, 2078552599,
		1568689850, 1568689850,
		865876872, 865876872,
		-1471385435, -1471385435,
		1816352571, 1816352571,
		1793963758, 1793963758,
		-1034600064, -1034600064,
		1475115274, 1475115274,
		-119634980, -119634980,
		661111294, 661111294,
		-1813882010, -1813882010,
		1347212898, 1347212898,
		-1293494866, -1293494866,
		-145417756,
		744132272}))
}

func singleNumber(nums []int) []int {
	xor := 0
	for i := 0; i < len(nums); i++ {
		xor ^= nums[i]
	}

	firstSetBitPos := 0

	for xor != 0 {
		if (xor & 1 << firstSetBitPos) != 0 {
			break
		}
		xor = xor >> 1
		firstSetBitPos++
	}

	set1 := 0
	set2 := 0
	for i := 0; i < len(nums); i++ {
		if (nums[i] & (1 << firstSetBitPos)) != 0 {
			set1 ^= nums[i]
		} else {
			set2 ^= nums[i]
		}
	}
	return []int{set1, set2}

}

func FindOddMissingNumber(ele []int) []int {
	numbers := []int{}
	xor := findXor(ele)
	position := findFirstRightPosition(xor)
	p1 := []int{}
	p2 := []int{}
	for i := 0; i < len(ele); i++ {
		if ele[i]&(1<<position) != 0 {
			p1 = append(p1, ele[i])
		} else {
			p2 = append(p2, ele[i])
		}
	}
	numbers = append(numbers, findXor(p1), findXor(p2))
	return numbers
}

func findFirstRightPosition(n int) int {
	pos := 0
	for n > 0 {
		if n&(1<<pos) != 0 {
			return pos
		}
		n = n >> 1
		pos++
	}
	return -1
}

func findXor(ele []int) int {
	xor := 0
	for i := 0; i < len(ele); i++ {
		xor ^= ele[i]
	}
	return xor
}
