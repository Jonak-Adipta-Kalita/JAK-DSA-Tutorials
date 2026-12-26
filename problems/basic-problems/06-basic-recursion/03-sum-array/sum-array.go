//go:build ignore

package main

import "fmt"

func sum_array(a []int) int {
	if len(a) == 0 {
		return 0
	}

	last := len(a) - 1
	return a[last] + sum_array(a[:last])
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

	fmt.Println(sum_array(a))
}
