//go:build ignore

package main

import (
	"fmt"
	"slices"
)

func isAnagramBruteForce(s, t string) bool {
	// Sort s & t and check if they are equal

	if len(s) != len(t) {
		return false
	}

	a, b := []rune(s), []rune(t)
	slices.Sort(a)
	slices.Sort(b)

	return slices.Equal(a, b)
}

func isAnagramOptimal(s, t string) bool {
	// Add the frequencies of chars in "s" and then subtract that of "t", and check if any frequency is non-zero

	if len(s) != len(t) {
		return false
	}

	frequencies := map[rune]int{}

	for _, it := range s {
		frequencies[it]++
	}

	for _, it := range t {
		frequencies[it]--
	}

	for _, it := range frequencies {
		if it != 0 {
			return false
		}
	}

	return true
}

func main() {
	var s, t string
	fmt.Print(">> ")
	fmt.Scan(&s, &t)

	fmt.Println(isAnagramBruteForce(s, t))
	fmt.Println(isAnagramOptimal(s, t))
}
