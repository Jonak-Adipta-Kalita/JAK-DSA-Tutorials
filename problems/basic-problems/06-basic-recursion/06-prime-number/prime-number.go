//go:build ignore

package main

import "fmt"

func check_prime(n, x int) bool {
	if x*x > n {
		return true
	}

	if n%x == 0 {
		return false
	}

	return check_prime(n, x+1)
}

func is_prime(n int) bool {
	return n > 1 && check_prime(n, 2)
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(is_prime(n))
}
