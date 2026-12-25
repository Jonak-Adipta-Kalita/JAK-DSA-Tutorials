//go:build ignore

package main

import "fmt"

func is_sorted(a []int) bool {
	for i := 0; i < len(a)-1; i++ {
		if a[i] > a[i+1] {
			return false
		}
	}

	return true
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
