//go:build ignore

package main

import "fmt"

func checkPalindrome(chars []rune, left, right int) bool {
	if left >= right {
		return true
	}

	if chars[left] != chars[right] {
		return false
	}

	return checkPalindrome(chars, left+1, right-1)
}

func isPalindrome(s string) bool {
	chars := []rune(s)
	return checkPalindrome(chars, 0, len(chars)-1)
}

func main() {
	var s string
	fmt.Print(">> ")
	fmt.Scan(&s)

	fmt.Println(isPalindrome(s))
}
