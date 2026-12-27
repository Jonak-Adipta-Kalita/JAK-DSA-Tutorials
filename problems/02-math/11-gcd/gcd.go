//go:build ignore

package main

import "fmt"

func gcd(a, b int) int {
	a, b = max(a, -a), max(b, -b)

	for a > 0 && b > 0 {
		if a > b {
			a %= b
		} else {
			b %= a
		}
	}

	if a == 0 {
		return b
	}

	return a
}

func main() {
	var a, b int
	fmt.Print(">> ")
	fmt.Scan(&a, &b)

	fmt.Println(gcd(a, b))
}
