//go:build ignore

package main

import "fmt"

func sumArray(a []int) int {
	sum := 0

	for _, v := range a {
		sum += v
	}

	return sum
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

	fmt.Println(sumArray(a))
}
