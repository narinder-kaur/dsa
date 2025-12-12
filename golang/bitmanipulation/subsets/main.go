package main

import (
	"fmt"
	"strconv"
)

func main() {
	n := []int{1, 4, 4}
	fmt.Println(findSubsets(n))
	fmt.Println(findUniqueSubsets(n))
}

func findSubsets(set []int) [][]int {
	powerSet := [][]int{}
	n := len(set)
	powerSetSize := 1 << n
	for i := 0; i < powerSetSize; i++ {
		subset := []int{}
		for j := 0; j < n; j++ {
			if i&(1<<j) != 0 {
				subset = append(subset, set[j])
			}
		}
		powerSet = append(powerSet, subset)
	}
	return powerSet
}

func findUniqueSubsets(set []int) [][]int {
	powerset := [][]int{}
	n := len(set)
	powersetsize := 1 << n
	seenMap := map[string]bool{}
	for i := 0; i < powersetsize; i++ {
		subset := []int{}
		key := ""
		for j := 0; j < n; j++ {
			if i&(1<<j) != 0 {
				subset = append(subset, set[j])
				key += strconv.Itoa(set[j])
			}
		}
		if _, exists := seenMap[key]; !exists {
			powerset = append(powerset, subset)
			seenMap[key] = true
		}
	}
	return powerset
}

func backtrack(res *[][]int, counts map[int]int, curSequence []int) {
	cs := make([]int, len(curSequence))
	copy(cs, curSequence)
	*res = append(*res, cs)

	for k := range counts {
		if counts[k] == 0 || (len(curSequence) > 0 && curSequence[len(curSequence)-1] > k) {
			continue
		}

		counts[k]--
		curSequence = append(curSequence, k)

		backtrack(res, counts, curSequence)

		counts[k]++
		curSequence = curSequence[:len(curSequence)-1]
	}
}

func subsetsWithDup(nums []int) [][]int {
	var res [][]int

	counts := make(map[int]int)
	for _, n := range nums {
		counts[n]++
	}

	backtrack(&res, counts, []int{} /*curSequence*/)

	return res
}
