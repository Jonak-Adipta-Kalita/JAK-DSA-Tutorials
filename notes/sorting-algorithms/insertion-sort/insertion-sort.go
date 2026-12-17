package main

import "fmt"

func main() {
	a := []uint{54, 23, 32, 45, 8, 4, 54, 5}

	for i := 1; i < len(a); i++ {
		key := a[i]
		j := i - 1

		for j >= 0 && a[j] > key {
			a[j+1] = a[j]
			j -= 1
		}

		a[j+1] = key
	}

	fmt.Println("sorted", a)
}
