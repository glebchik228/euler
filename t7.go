package main

import "fmt"

func main() {
	arr := make([]bool, 1000000)
	count := 0
	for i := 2; i < len(arr); i++ {
		if arr[i] == false {
			count++
			if count == 10001 {
				fmt.Println(i)
				return
			}
			for j := i * i; j < len(arr); j += i {
				arr[j] = true
			}
		}
	}
}
