//go:build ignore

package main

import "fmt"

func second_highest_occurring(a []int) int {
	// TODO
	return 0
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	a := make([]int, n)
	fmt.Print(">> ")
	for i := range a {
		fmt.Scan(&a[i])
	}

	fmt.Println(second_highest_occurring(a))
}
