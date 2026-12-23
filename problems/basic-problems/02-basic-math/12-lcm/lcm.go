//go:build ignore

package main

import "fmt"

func lcm(a, b int) int {
	// TODO
	return 0
}

func main() {
	var a, b int
	fmt.Print(">> ")
	fmt.Scan(&a, &b)

	fmt.Println(lcm(a, b))
}
