//go:build ignore

package main

import "fmt"

func reverse_chars(chars []rune, left, right int) {
	if left >= right {
		return
	}

	chars[left], chars[right] = chars[right], chars[left]

	reverse_chars(chars, left+1, right-1)
}

func reverse_string(s string) string {
	chars := []rune(s)
	reverse_chars(chars, 0, len(chars)-1)
	return string(chars)
}

func main() {
	var s string
	fmt.Print(">> ")
	fmt.Scan(&s)

	fmt.Println(reverse_string(s))
}
