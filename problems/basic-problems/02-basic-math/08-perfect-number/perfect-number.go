//go:build ignore

package main

import "fmt"

func is_perfect(n int) bool {
	if n < 2 {
		return false
	}

	sum := 1

	for i := 2; i <= n/i; i++ {
		if n%i == 0 {
			sum += i

			if n/i != i {
				sum += n / i
			}
		}
	}

	return sum == n
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(is_perfect(n))
}
