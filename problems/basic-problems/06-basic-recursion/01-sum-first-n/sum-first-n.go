//go:build ignore

package main

import "fmt"

func sumFirstN(n int) int {
	if n <= 0 {
		return 0
	}

	return n + sumFirstN(n-1)
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(sumFirstN(n))
}
