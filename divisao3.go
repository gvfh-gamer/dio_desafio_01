package main

import "fmt"

func main() {
	fmt.Println(divisao3(100))

}

func divisao3(n int) []int {
	x := []int{}
	for i := 1; i < n; i++ {
		if i%3 == 0 {
			x = append(x, i)
		}
	}
	return x
}
