//go:build ignore

package main

import "fmt"

func count_all_digits(n int) int {
	// TODO
	return 0
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(count_all_digits(n))
}
