//go:build ignore

package main

import "fmt"

func gcd(a, b int) int {
	// TODO
	return 0
}

func main() {
	var a, b int
	fmt.Print(">> ")
	fmt.Scan(&a, &b)

	fmt.Println(gcd(a, b))
}
