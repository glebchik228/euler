package main

import "fmt"

func main() {
	var a uint64
	a = 600851475143
	var i uint64 = 2
	for a != 1 {
		for a%i == 0 {
			a /= i
		}
		i++
	}
	fmt.Println(i - 1)
}
