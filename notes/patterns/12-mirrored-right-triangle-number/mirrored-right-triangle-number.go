//go:build ignore

package main

import (
	"fmt"
	"strings"
)

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		spaces := strings.Repeat(" ", 2*(n-i-1))

		for j := 1; j <= i+1; j++ {
			fmt.Print(j)
		}

		fmt.Print(spaces)

		for j := i + 1; j >= 1; j-- {
			fmt.Print(j)
		}

		fmt.Println()
	}
}
