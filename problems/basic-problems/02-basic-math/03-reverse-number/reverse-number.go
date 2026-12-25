//go:build ignore

package main

import "fmt"

func reverse_number(n int) int {
	// Go's / and % keep the sign, so negatives work as they are
	revNum := 0

	for n != 0 {
		revNum = revNum*10 + n%10
		n /= 10
	}

	return revNum
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(reverse_number(n))
}
