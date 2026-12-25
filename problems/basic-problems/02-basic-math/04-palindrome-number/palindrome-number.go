//go:build ignore

package main

import "fmt"

func is_palindrome(n int) bool {
	if n < 0 {
		return false
	}

	original := n
	revNum := 0

	for n > 0 {
		revNum = revNum*10 + n%10
		n /= 10
	}

	return revNum == original
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(is_palindrome(n))
}
