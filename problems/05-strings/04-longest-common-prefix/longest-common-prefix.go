//go:build ignore

package main

import (
	"fmt"
	"slices"
)

func longestCommonPrefix_BruteForce(words []string) string {
	if len(words) == 0 {
		return ""
	}

	slices.Sort(words)

	first := words[0]
	last := words[len(words)-1]

	length := 0

	for length < len(first) && length < len(last) &&
		first[length] == last[length] {
		length++
	}

	return first[0:length]
}

func longestCommonPrefix_Optimal(words []string) string {
	if len(words) == 0 {
		return ""
	}

	slices.Sort(words)

	first := words[0]

	for i, val := range first {
		for row := 1; row < len(words); row++ {
			if i >= len(words[row]) || rune(words[row][i]) != val {
				return first[0:i]
			}
		}
	}

	return first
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

	fmt.Println(longestCommonPrefix_BruteForce(words))
	fmt.Println(longestCommonPrefix_Optimal(words))
}
