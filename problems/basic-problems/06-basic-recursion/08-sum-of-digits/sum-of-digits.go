//go:build ignore

package main

import "fmt"

func sum_of_digits(n int) int {
	if n == 0 {
		return 0
	}

	return n%10 + sum_of_digits(n/10)
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)
	n = max(n, -n)

	fmt.Println(sum_of_digits(n))
}
