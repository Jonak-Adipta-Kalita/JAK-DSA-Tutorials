//go:build ignore

package main

import (
	"fmt"
	"math"
	"slices"
)

func divisors_withBruteForce(n int) []int {
	divisors := []int{}

	for i := 1; i <= n; i++ {
		if n%i == 0 {
			divisors = append(divisors, i)
		}
	}

	return divisors
}

func divisors_withSqrt(n int) []int {
	divisors := []int{}

	for i := 1; i <= int(math.Sqrt(float64(n))); i++ {
		if n%i == 0 {
			divisors = append(divisors, i)

			if n/i != i {
				divisors = append(divisors, n/i)
			}
		}
	}

	slices.Sort(divisors)
	return divisors
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(divisors_withBruteForce(n))
	fmt.Println(divisors_withSqrt(n))
}
