//go:build ignore

package main

import "fmt"

func divisors(n int) []int {
	// TODO
	return nil
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(divisors(n))
}
