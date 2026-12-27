//go:build ignore

package main

import "fmt"

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	for i := 0; i < n; i++ {
		for ch := 'A'; ch <= 'A'+rune(i); ch++ {
			fmt.Print(string(ch))
		}
		fmt.Println()
	}
}
