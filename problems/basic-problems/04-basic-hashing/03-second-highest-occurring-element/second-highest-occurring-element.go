//go:build ignore

package main

import "fmt"

func secondHighestOccurring(a []int) int {
	frequency := map[int]int{}

	for _, val := range a {
		frequency[val]++
	}

	highestKey, highestVal := -1, 0
	secondKey, secondVal := -1, 0
	for key, val := range frequency {
		if val > highestVal {
			secondKey, secondVal = highestKey, highestVal
			highestKey, highestVal = key, val
		} else if val == highestVal {
			highestKey = min(highestKey, key)
		} else if val > secondVal || (val == secondVal && key < secondKey) {
			secondKey, secondVal = key, val
		}
	}

	return secondKey
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	a := make([]int, n)
	fmt.Print(">> ")
	for i := range a {
		fmt.Scan(&a[i])
	}

	fmt.Println(secondHighestOccurring(a))
}
