//go:build ignore

package main

import (
	"fmt"
	"strings"
)

func isRotationBruteForce(s, t string) bool {
	// Try every rotations of "s"

	if len(s) != len(t) {
		return false
	}

	if len(s) == 0 && len(t) == 0 {
		return true
	}

	for i := 0; i < len(s); i++ {
		rotated := s[i:] + s[:i]

		if rotated == t {
			return true
		}
	}

	return false
}

func isRotationOptimal(s, t string) bool {
	// Do t+t, then check if "s" is a substring of that

	if len(s) != len(t) {
		return false
	}

	joined := t + t

	return strings.Contains(joined, s)
}

func main() {
	var s, t string
	fmt.Print(">> ")
	fmt.Scan(&s, &t)

	fmt.Println(isRotationBruteForce(s, t))
	fmt.Println(isRotationOptimal(s, t))
}
