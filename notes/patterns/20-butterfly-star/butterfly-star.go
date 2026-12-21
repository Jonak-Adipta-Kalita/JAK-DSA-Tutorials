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
		stars := strings.Repeat("*", i+1)
		spaces := strings.Repeat(" ", 2*(n-i-1))

		fmt.Println(stars + spaces + stars)
	}

	for i := 1; i < n; i++ {
		stars := strings.Repeat("*", n-i)
		spaces := strings.Repeat(" ", 2*i)

		fmt.Println(stars + spaces + stars)
	}
}
