//go:build ignore

package main

import (
	"fmt"
	"slices"
)

// I am only gonna implement the Sieve of Eratosthenes, no reason in implementing the divisor b.s. ;-;

func count_primes(n int) []int {
	primes := []int{}

	if n < 2 {
		return primes
	}

	isPrimeMarked := slices.Repeat([]bool{true}, n+1)
	isPrimeMarked[0] = false
	isPrimeMarked[1] = false

	for p := 2; p <= n/p; p++ {
		if !isPrimeMarked[p] {
			continue
		}

		for factor := p; factor <= n/p; factor++ {
			multiple := p * factor
			isPrimeMarked[multiple] = false
		}
	}

	for i := 2; i <= n; i++ {
		if isPrimeMarked[i] {
			primes = append(primes, i)
		}
	}

	return primes
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(count_primes(n))
}
