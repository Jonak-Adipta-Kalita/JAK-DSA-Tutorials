//go:build ignore

package main

import "fmt"

func sum_of_digits(n int) int {
	// TODO
	return 0
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(sum_of_digits(n))
}
