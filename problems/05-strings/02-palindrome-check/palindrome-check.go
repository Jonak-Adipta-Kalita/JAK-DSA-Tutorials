//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func isPalindromeWord(s string) bool {
	// TODO
	return false
}

// Only ASCII letters and digits count, and case is ignored
type linePalindrome struct{}

func (p linePalindrome) isPalindrome(s string) bool {
	// TODO
	return false
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Single Word >> ")
	line, _ := reader.ReadString('\n')

	word := ""
	if fields := strings.Fields(line); len(fields) > 0 {
		word = fields[0]
	}
	fmt.Println(isPalindromeWord(word))

	fmt.Print("Full Sentence >> ")
	sentence, _ := reader.ReadString('\n')

	obj := linePalindrome{}
	fmt.Println(obj.isPalindrome(sentence))
}
