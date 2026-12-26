//go:build ignore

package main

import "fmt"

func reverse_array_WithNewArray(a *[]int) {
	if len(*a) <= 0 {
		return
	}

	reversed := make([]int, 0, len(*a))

	for i := len(*a) - 1; i >= 0; i-- {
		reversed = append(reversed, (*a)[i])
	}

	*a = reversed
}

func reverse_array_InPlace(a *[]int) {
	for i := 0; i < int(len(*a)/2); i++ {
		j := len(*a) - 1 - i

		(*a)[i], (*a)[j] = (*a)[j], (*a)[i]
	}

	// Or: Do a while loop, with i = 0 and j = end, increment i and decrement j; till i < j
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

	reverse_array_WithNewArray(&a)
	fmt.Println(a)

	reverse_array_InPlace(&a)
	fmt.Println(a)
}
