//go:build ignore

package main

import "fmt"

func largest_digit(n int) int {
	if n < 0 {
		n = -n
	}

	largest := 0

	for n > 0 {
		largest = max(largest, n%10)
		n /= 10
	}

	return largest
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(largest_digit(n))
}
