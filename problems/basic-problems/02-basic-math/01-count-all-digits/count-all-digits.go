//go:build ignore

package main

import "fmt"

func count_all_digits(n int) int {
	if n == 0 {
		return 1
	}

	if n < 0 {
		n = -n
	}

	counter := 0

	for n > 0 {
		n /= 10
		counter++
	}

	return counter
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(count_all_digits(n))
}
