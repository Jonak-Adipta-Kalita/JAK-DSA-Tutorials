//go:build ignore

package main

import "fmt"

func isAnagram(s, t string) bool {
	// TODO
	return false
}

func main() {
	var s, t string
	fmt.Print(">> ")
	fmt.Scan(&s, &t)

	fmt.Println(isAnagram(s, t))
}
