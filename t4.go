package main

import (
	"fmt"
	"strconv"
)

func main() {
	res := 0
	for i := 1000; i > 99; i-- {
		for j := 1000; j > 99; j-- {
			if isPalindrome(i * j) {
				res = max(res, i*j)
			}
		}
	}
	fmt.Println(res)
}

func isPalindrome(n int) bool {
	s := strconv.Itoa(n)
	// fmt.Println(s)
	for i := 0; i < len(s)/2; i++ {
		if s[i] != s[len(s)-1-i] {
			// fmt.Println(s[i], s[len(s)-1-i])
			return false
		}
	}
	return true
}
