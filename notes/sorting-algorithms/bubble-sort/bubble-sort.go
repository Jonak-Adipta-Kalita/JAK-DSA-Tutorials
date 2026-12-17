//go:build ignore

package main

import "fmt"

func main() {
	a := []int{54, 23, 32, 45, 8, 4, 54, 5}

	for i := range a {
		to_swap := false

		for j := range len(a) - i - 1 {
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]

				to_swap = true
			}

			fmt.Println(a)
		}

		if !to_swap {
			break
		}

		fmt.Println()
	}
}
