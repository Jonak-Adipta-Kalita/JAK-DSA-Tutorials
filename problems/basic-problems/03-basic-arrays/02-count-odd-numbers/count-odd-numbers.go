//go:build ignore

package main

import "fmt"

func countOdd(a []int) int {
	count := 0

	for _, num := range a {
		if num%2 != 0 {
			count++
		}
	}

	return count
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

	fmt.Println(countOdd(a))
}
