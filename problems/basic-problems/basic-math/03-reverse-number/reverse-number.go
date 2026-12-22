//go:build ignore

package main

import "fmt"

func reverse_number(n int) int {
	// TODO
	return 0
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(reverse_number(n))
}
