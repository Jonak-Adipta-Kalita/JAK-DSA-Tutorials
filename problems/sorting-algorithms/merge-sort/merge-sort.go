package main

import (
	"fmt"
)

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

func merge_sort(a []uint) []uint {
	if len(a) <= 1 {
		return a
	}

	mid_index := len(a) / 2

	left := merge_sort(a[:mid_index])
	right := merge_sort(a[mid_index:])

	return merge(left, right)
}

func main() {
	a := []uint{54, 23, 32, 45, 8, 4, 54, 5}
	fmt.Println("sorted", merge_sort(a))
}
