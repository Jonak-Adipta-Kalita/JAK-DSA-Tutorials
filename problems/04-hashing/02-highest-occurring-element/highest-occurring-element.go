//go:build ignore

package main

import "fmt"

func highestOccurring(a []int) int {
	frequency := map[int]int{}

	for _, val := range a {
		frequency[val]++
	}

	highestKey := 0
	highestVal := 0
	for key, val := range frequency {
		if val > highestVal || (val == highestVal && key < highestKey) {
			highestKey = key
			highestVal = val
		}
	}

	return highestKey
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

	fmt.Println(highestOccurring(a))
}
