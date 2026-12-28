//go:build ignore

package main

import "fmt"

func isIsomorphic(s, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sToT := make(map[byte]byte)
	tToS := make(map[byte]byte)

	for i := 0; i < len(s); i++ {
		source, target := s[i], t[i]

		if mapped, ok := sToT[source]; ok && mapped != target {
			return false
		}
		if mapped, ok := tToS[target]; ok && mapped != source {
			return false
		}

		sToT[source] = target
		tToS[target] = source
	}

	return true
}

func main() {
	var s, t string
	fmt.Print(">> ")
	fmt.Scan(&s, &t)

	fmt.Println(isIsomorphic(s, t))
}
