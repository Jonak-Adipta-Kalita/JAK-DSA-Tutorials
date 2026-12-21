//go:build ignore

package main

import "fmt"

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	num := 1
	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			fmt.Print(num, " ")
			num++
		}
		fmt.Println()
	}
}
