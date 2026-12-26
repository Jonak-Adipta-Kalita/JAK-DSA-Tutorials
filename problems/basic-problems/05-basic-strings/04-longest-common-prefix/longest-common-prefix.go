//go:build ignore

package main

import "fmt"

func longestCommonPrefix(words []string) string {
	// TODO
	return ""
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	words := make([]string, n)
	fmt.Print(">> ")
	for i := range words {
		fmt.Scan(&words[i])
	}

	fmt.Println(longestCommonPrefix(words))
}
