//go:build ignore

package main

import "fmt"

func is_perfect(n int) bool {
	// TODO
	return false
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(is_perfect(n))
}
