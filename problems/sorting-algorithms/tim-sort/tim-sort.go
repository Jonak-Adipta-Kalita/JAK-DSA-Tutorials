package main

import "fmt"

const RUN = 4

func insertionSort(a []uint, low, high int) {
	for i := low + 1; i <= high; i++ {
		key := a[i]
		j := i - 1

		for j >= low && a[j] > key {
			a[j+1] = a[j]
			j--
		}

		a[j+1] = key
	}
}

func merge(left, right []uint) []uint {
	res := make([]uint, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			res = append(res, left[i])
			i++
		} else {
			res = append(res, right[j])
			j++
		}
	}

	res = append(res, left[i:]...)
	res = append(res, right[j:]...)

	return res
}

func main() {
	a := []uint{54, 23, 32, 45, 8, 4, 54, 5}
	n := len(a)

	for low := 0; low < n; low += RUN {
		high := min(low+RUN-1, n-1)
		insertionSort(a, low, high)
	}

	for size := RUN; size < n; size *= 2 {
		for low := 0; low < n; low += 2 * size {
			mid := min(low+size, n)
			end := min(low+2*size, n)

			if mid >= end {
				continue
			}

			merged := merge(a[low:mid], a[mid:end])
			copy(a[low:end], merged)
		}
	}

	fmt.Println("sorted:", a)
}
