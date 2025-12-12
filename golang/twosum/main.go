package main

import "fmt"

func main() {
	fmt.Println(twoSumAllPairs([]int{1, 5, 2, 6, 8, 4, 4, 6, 7}, 8))
	fmt.Println(twoSum([]int{1, 5, 2, 6, 8, 4, 4, 6, 7}, 8))
}

func twoSum(nums []int, target int) []int {

	intmap := make(map[int]int)

	for i, num := range nums {
		if intmap[num] == 0 {
			intmap[num] = i + 1
		} else {
			if num == target-num {
				return []int{intmap[num] - 1, i}
			}
		}
	}

	var res []int
	for i, num := range nums {
		c := target - num
		if c != num {
			if intmap[c] != 0 {
				fmt.Println(intmap[c])
				res = []int{i, intmap[c] - 1}
				break
			}
		}
	}
	return res
}

func twoSumAllPairs(nums []int, target int) [][]int {

	intmap := make(map[int]int)

	for i, num := range nums {
		intmap[num] = i
	}

	var res = [][]int{}
	for i, num := range nums {
		c := target - num
		if intmap[c] != 0 {
			res = append(res, []int{i, intmap[c]})
		}
	}
	return res
}
