//go:build ignore

package main

import "fmt"

func checkPrime(n, x int) bool {
	if x*x > n {
		return true
	}

	if n%x == 0 {
		return false
	}

	return checkPrime(n, x+1)
}

func isPrime(n int) bool {
	return n > 1 && checkPrime(n, 2)
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(isPrime(n))
}
