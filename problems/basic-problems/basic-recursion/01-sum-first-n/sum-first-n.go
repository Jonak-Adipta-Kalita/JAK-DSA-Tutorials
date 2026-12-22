//go:build ignore

package main

import "fmt"

func sum_first_n(n int) int {
	// TODO
	return 0
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(sum_first_n(n))
}
