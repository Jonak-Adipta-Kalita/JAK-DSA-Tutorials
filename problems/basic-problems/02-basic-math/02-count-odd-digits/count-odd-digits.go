//go:build ignore

package main

import "fmt"

func count_odd_digits(n int) int {
	if n < 0 {
		n = -n
	}

	counter := 0

	for n > 0 {
		if (n%10)%2 != 0 {
			counter++
		}
		n /= 10
	}

	return counter
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(count_odd_digits(n))
}
