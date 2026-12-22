//go:build ignore

package main

import "fmt"

func reverse_array(a []int) []int {
	// TODO
	return nil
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

	fmt.Println(reverse_array(a))
}
