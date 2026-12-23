//go:build ignore

package main

import "fmt"

func factorial(n int) int {
	// TODO
	return 0
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(factorial(n))
}
