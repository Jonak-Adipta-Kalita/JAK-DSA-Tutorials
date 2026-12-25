//go:build ignore

package main

import (
	"fmt"
	"math/big"
)

func factorial(n int) *big.Int {
	val := big.NewInt(1)

	for i := 2; i <= n; i++ {
		val.Mul(val, big.NewInt(int64(i)))
	}

	return val
}

func main() {
	var n int
	fmt.Print(">> ")
	fmt.Scan(&n)

	fmt.Println(factorial(n))
}
