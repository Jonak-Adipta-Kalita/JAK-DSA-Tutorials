//go:build ignore

package main

import "fmt"

func check_palindrome(chars []rune, left, right int) bool {
	if left >= right {
		return true
	}

	if chars[left] != chars[right] {
		return false
	}

	return check_palindrome(chars, left+1, right-1)
}

func is_palindrome(s string) bool {
	chars := []rune(s)
	return check_palindrome(chars, 0, len(chars)-1)
}

func main() {
	var s string
	fmt.Print(">> ")
	fmt.Scan(&s)

	fmt.Println(is_palindrome(s))
}
