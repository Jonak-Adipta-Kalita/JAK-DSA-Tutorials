//go:build ignore

package main

import "fmt"

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		for j := 1; j <= n-i; j++ {
			fmt.Print("*")
		}
		fmt.Println()
	}
}
