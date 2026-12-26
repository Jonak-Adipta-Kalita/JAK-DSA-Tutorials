//go:build ignore

package main

import "fmt"

func sum_first_n(n int) int {
	if n <= 0 {
		return 0
	}

	return n + sum_first_n(n-1)
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(sum_first_n(n))
}
