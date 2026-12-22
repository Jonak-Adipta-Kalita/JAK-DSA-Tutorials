//go:build ignore

package main

import "fmt"

func is_isomorphic(s, t string) bool {
	// TODO
	return false
}

func main() {
	var s, t string
	fmt.Print(">> ")
	fmt.Scan(&s, &t)

	fmt.Println(is_isomorphic(s, t))
}
