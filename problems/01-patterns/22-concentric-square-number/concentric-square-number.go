//go:build ignore

package main

import "fmt"

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	size := 2*n - 1

	for i := 0; i < size; i++ {
		for j := 0; j < size; j++ {
			layer := min(i, j, size-1-i, size-1-j)
			fmt.Print(n - layer)
		}
		fmt.Println()
	}
}
