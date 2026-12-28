//go:build ignore

package main

import "fmt"

func isIsomorphic(s, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sToT := map[byte]byte{}
	toToS := map[byte]byte{}

	for i := range s {
		source := s[i]
		target := t[i]

		sToTSource, ok := sToT[source]

		if ok && sToT[sToTSource] != target {
			return false
		}

		toToSSource, ok := toToS[target]

		if ok && toToSSource != source {
			return false
		}

		sToT[source] = target
		toToS[target] = source
	}

	return true
}

func main() {
	var s, t string
	fmt.Print(">> ")
	fmt.Scan(&s, &t)

	fmt.Println(isIsomorphic(s, t))
}
