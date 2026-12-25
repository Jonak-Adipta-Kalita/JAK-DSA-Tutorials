//go:build ignore

package main

import "fmt"

func is_armstrong(n int) bool {
	if n < 0 {
		return false
	}

	digits := 0
	for temp := n; temp > 0; temp /= 10 {
		digits++
	}

	sum := 0
	for temp := n; temp > 0; temp /= 10 {
		power := 1
		for i := 0; i < digits; i++ {
			power *= temp % 10
		}
		sum += power
	}

	return sum == n
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(is_armstrong(n))
}
