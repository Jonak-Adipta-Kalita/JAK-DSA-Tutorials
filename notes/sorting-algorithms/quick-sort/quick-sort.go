package main

import "fmt"

func partition(a []uint, low, high int) int {
	pivot := a[high]
	i := low - 1

	for j := low; j < high; j++ {
		if a[j] < pivot {
			i++
			a[i], a[j] = a[j], a[i]
		}
	}

	a[i+1], a[high] = a[high], a[i+1]

	return i + 1
}

func quick_sort(a []uint, low, high int) {
	if low >= high {
		return
	}

	i := partition(a, low, high)

	quick_sort(a, low, i-1)
	quick_sort(a, i+1, high)
}

func main() {
	a := []uint{54, 23, 32, 45, 8, 4, 54}
	quick_sort(a, 0, len(a)-1)

	fmt.Println("sorted:", a)
}
