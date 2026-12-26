//go:build ignore

package main

import "fmt"

func reverseArray(a []int) []int {
	if len(a) <= 1 {
		return a
	}

	last := len(a) - 1
	a[0], a[last] = a[last], a[0]
	reverseArray(a[1:last])

	return a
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

	fmt.Println(reverseArray(a))
}
