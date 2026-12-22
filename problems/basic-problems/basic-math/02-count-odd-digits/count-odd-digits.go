//go:build ignore

package main

import "fmt"

func count_odd_digits(n int) int {
	// TODO
	return 0
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(count_odd_digits(n))
}
