//go:build ignore

package main

import "fmt"

func reverseString(s string) string {
	// TODO
	return ""
}

func main() {
	var s string
	fmt.Print(">> ")
	fmt.Scan(&s)

	fmt.Println(reverseString(s))
}
