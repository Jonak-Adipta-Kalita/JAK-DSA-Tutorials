//go:build ignore

package main

import (
	"fmt"
	"slices"
)

func useHashArray(arr, queries []int) {
	// precompute
	minValue, maxValue := 0, 0
	if len(arr) > 0 {
		minValue, maxValue = slices.Min(arr), slices.Max(arr)
	}

	hashArray := make([]int, maxValue-minValue+1)
	for _, number := range arr {
		hashArray[number-minValue]++
	}

	for _, number := range queries {
		if number < minValue || number > maxValue {
			fmt.Println(0)
		} else {
			fmt.Println(hashArray[number-minValue])
		}
	}
}

func useHashMap(arr, queries []int) {
	// precompute
	hashMap := map[int]int{}
	for _, number := range arr {
		hashMap[number]++
	}

	for _, number := range queries {
		fmt.Println(hashMap[number])
	}
}

func main() {
	arr := []int{1, 3, 2, 1, 3, 1}
	queries := []int{1, 4, 2, 3, 12}

	// useHashArray(arr, queries)
	useHashMap(arr, queries)
}
