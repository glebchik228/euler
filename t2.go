package main

import "fmt"

func main() {
	var sum int
	lst := 1
	for i := 1; i < 4000000; {
		if i%2 == 0 {
			sum += i
		}
		i, lst = i+lst, i
	}
	fmt.Println(sum)
}
