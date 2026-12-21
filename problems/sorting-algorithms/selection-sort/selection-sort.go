package main

import "fmt"

func main() {
	a := []uint{54, 23, 32, 45, 8, 4, 54, 5}

	for i := range len(a) - 1 {
		smallest_i := i

		for j := i + 1; j < len(a); j++ {
			if a[j] < a[smallest_i] {
				smallest_i = j
			}
		}

		a[smallest_i], a[i] = a[i], a[smallest_i]
	}

	fmt.Println("sorted", a)
}
