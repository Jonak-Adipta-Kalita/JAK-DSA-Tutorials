//go:build ignore

package main

import "fmt"

func reverseChars(chars []rune, left, right int) {
	if left >= right {
		return
	}

	chars[left], chars[right] = chars[right], chars[left]

	reverseChars(chars, left+1, right-1)
}

func reverseString(s string) string {
	chars := []rune(s)
	reverseChars(chars, 0, len(chars)-1)
	return string(chars)
}

func main() {
	var s string
	fmt.Print(">> ")
	fmt.Scan(&s)

	fmt.Println(reverseString(s))
}
