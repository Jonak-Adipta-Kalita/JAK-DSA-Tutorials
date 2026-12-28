//go:build ignore

package main

import "fmt"

func largestOddNumber(s string) string {
	i := 0
	j := len(s) - 1

	for ; j >= 0; j-- {
		if int(s[j]-'0')%2 != 0 {
			break
		}
	}

	for ; i <= j; i++ {
		if int(s[i]) != '0' {
			break
		}
	}

	return s[i : j-i+1]
}

func main() {
	var s string
	fmt.Print(">> ")
	fmt.Scan(&s)

	fmt.Println(largestOddNumber(s))
}
