//go:build ignore

package main

import (
	"fmt"
	"math"
	"slices"
)

func divisorsWithBruteForce(n int) []int {
	divisors := []int{}

	for i := 1; i <= n; i++ {
		if n%i == 0 {
			divisors = append(divisors, i)
		}
	}

	return divisors
}

func divisorsWithSqrt(n int) []int {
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

	fmt.Println(divisorsWithBruteForce(n))
	fmt.Println(divisorsWithSqrt(n))
}
