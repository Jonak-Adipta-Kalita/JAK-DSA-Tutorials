//go:build ignore

package main

import "fmt"

func sumOfDigits(n int) int {
	if n == 0 {
		return 0
	}

	return n%10 + sumOfDigits(n/10)
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)
	n = max(n, -n)

	fmt.Println(sumOfDigits(n))
}
