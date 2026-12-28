//go:build ignore

package main

import "fmt"

func reverseString(s string) string {
	r := []rune(s)

	left := 0
	right := len(r) - 1

	for left < right {
		r[left], r[right] = r[right], r[left]
		left++
		right--
	}

	return string(r)
}

func main() {
	var s string
	fmt.Print(">> ")
	fmt.Scan(&s)

	fmt.Println(reverseString(s))
}
