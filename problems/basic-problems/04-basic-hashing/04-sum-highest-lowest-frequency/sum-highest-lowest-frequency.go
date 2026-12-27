//go:build ignore

package main

import "fmt"

func sumHighestLowestFrequency(a []int) int {
	if len(a) == 0 {
		return -1
	}

	frequencies := map[int]int{}

	for _, num := range a {
		frequencies[num]++
	}

	maxFreq, minFreq := 0, len(a)
	for _, freq := range frequencies {
		maxFreq = max(maxFreq, freq)
		minFreq = min(minFreq, freq)
	}

	return maxFreq + minFreq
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

	fmt.Println(sumHighestLowestFrequency(a))
}
