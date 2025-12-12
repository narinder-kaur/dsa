package main

import "fmt"

func main() {
	fmt.Println(findLongestPalindromicStringLength("abdadb"))
	// fmt.Println(findLongestPalindromicStringLength("abadb"))
	fmt.Println(findLongestPalindromicStringLength("aa"))
}

func findLongestPalindromicStringLength(s string) int {
	mp := make(map[int]int)
	answer := 0
	mask := 0
	mp[0] = -1

	for i := 0; i < len(s); i++ {
		temp := s[i] - 97 // assuming all chars are lower
		mask = mask ^ (1 << temp)
		if val, exist := mp[mask]; exist {
			answer = max(answer, i-val)
		} else {
			mp[mask] = i
		}

		for j := 0; j < len(s); j++ {
			mask2 := mask ^ (1 << j)
			if val, exists := mp[mask2]; exists {
				answer = max(answer, i-val)
			}
		}
	}
	return answer

}
