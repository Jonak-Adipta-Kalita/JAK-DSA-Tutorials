//go:build ignore

package main

import "fmt"

func is_palindrome(s string) bool {
	// TODO
	return false
}

func main() {
	var s string
	fmt.Print(">> ")
	fmt.Scan(&s)

	fmt.Println(is_palindrome(s))
}
