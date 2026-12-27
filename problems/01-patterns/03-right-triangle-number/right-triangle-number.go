//go:build ignore

package main

import "fmt"

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			fmt.Print(j + 1)
		}

		fmt.Println()
	}
}
