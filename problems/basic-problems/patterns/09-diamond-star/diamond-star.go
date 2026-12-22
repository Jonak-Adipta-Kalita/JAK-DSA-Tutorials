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
		spaces := strings.Repeat(" ", n-i)
		stars := strings.Repeat("*", 2*i+1)

		fmt.Println(spaces, stars, spaces)
	}

	for i := 0; i < n; i++ {
		stars := strings.Repeat("*", 2*(n-i)-1)
		spaces := strings.Repeat(" ", i+1)

		fmt.Println(spaces, stars, spaces)
	}
}
