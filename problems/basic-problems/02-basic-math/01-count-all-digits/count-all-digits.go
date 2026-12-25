//go:build ignore

package main

import (
	"fmt"
	"math"
)

func count_all_digits(n int) int {
	counter := 0

	for n > 0 {
		n = int(math.Floor(float64(n / 10)))
		counter++
	}

	return counter
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(count_all_digits(n))
}
