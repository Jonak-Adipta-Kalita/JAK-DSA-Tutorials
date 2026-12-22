//go:build ignore

package main

import "fmt"

func is_sorted(a []int) bool {
	// TODO
	return false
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

	fmt.Println(is_sorted(a))
}
