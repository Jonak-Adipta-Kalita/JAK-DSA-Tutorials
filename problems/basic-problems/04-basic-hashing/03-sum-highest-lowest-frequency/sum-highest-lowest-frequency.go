//go:build ignore

package main

import "fmt"

func sum_highest_lowest_frequency(a []int) int {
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

	fmt.Println(sum_highest_lowest_frequency(a))
}
