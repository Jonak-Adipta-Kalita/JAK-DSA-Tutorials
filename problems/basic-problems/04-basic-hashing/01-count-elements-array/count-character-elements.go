//go:build ignore

package main

import "fmt"

func useHashArray(arr, queries []rune) {
	// precompute
	hashArray := [256]int{}
	for _, ch := range arr {
		hashArray[ch]++
	}

	for _, ch := range queries {
		fmt.Println(hashArray[ch])
	}
}

func useHashMap(arr, queries []rune) {
	// precompute
	hashMap := map[rune]int{}
	for _, ch := range arr {
		hashMap[ch]++
	}

	for _, ch := range queries {
		fmt.Println(hashMap[ch])
	}
}

func main() {
	arr := []rune{'a', 'b', 'c', 'a', 'b', 'a'}
	queries := []rune{'a', 'b', 'c', 'z'}

	// useHashArray(arr, queries)
	useHashMap(arr, queries)
}
