package main

import "fmt"

func main() {
	sequence := []int{3, 4, 2, 8, 10}
	fmt.Println(findLongestIncreasingSequence(sequence))
	fmt.Println(findLongestIncreasingSequenceBinary(sequence))
}

func findLongestIncreasingSequence(seq []int) int {
	lis := make([]int, len(seq))
	lis[0] = 1

	for i := 0; i < len(seq); i++ {
		lis[i] = 1
		for j := 0; j < i; j++ {
			if seq[j] < seq[i] {
				lis[i] = max(lis[i], lis[j]+1)
			}
		}
	}
	maxcount := lis[0]
	for i := 1; i < len(seq); i++ {
		maxcount = max(maxcount, lis[i])
	}
	return maxcount
}

func findLongestIncreasingSequenceBinary(seq []int) int {
	list := []int{seq[1]}
	for i := 1; i < len(seq); i++ {
		if seq[i] > list[len(list)-1] {
			list = append(list, seq[i])
		} else {
			c := FindCeil(list, 0, len(list)-1, seq[i])
			list[c] = seq[i]
		}
	}

	return len(list) + 1
}

func FindCeil(list []int, l, r int, ele int) int {
	for l < r {
		m := (l + r) / 2
		if list[m] >= ele {
			r = m
		} else {
			l = m + 1
		}
	}

	return r
}
