//go:build ignore

package main

import "fmt"

func lcm(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}

	a, b = max(a, -a), max(b, -b)
	x, y := a, b

	for x > 0 && y > 0 {
		if x > y {
			x %= y
		} else {
			y %= x
		}
	}

	// one of them is 0 now, the other is the gcd
	return a / (x + y) * b
}

func main() {
	var a, b int
	fmt.Print(">> ")
	fmt.Scan(&a, &b)

	fmt.Println(lcm(a, b))
}
