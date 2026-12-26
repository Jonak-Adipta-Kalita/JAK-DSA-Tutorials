//go:build ignore

package main

import "fmt"

func is_palindrome(s string) bool {
	chars := []rune(s)
	left, right := 0, len(chars)-1

	for left < right {
		if chars[left] != chars[right] {
			return false
		}

		left++
		right--
	}

	return true
}

func main() {
	var s string
	fmt.Print(">> ")
	fmt.Scan(&s)

	fmt.Println(is_palindrome(s))
}
