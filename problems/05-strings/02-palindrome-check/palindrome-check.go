//go:build ignore

package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func isPalindromeWord(s string) bool {
	left := 0
	right := len(s) - 1

	for left < right {
		if s[left] != s[right] {
			return false
		}

		left++
		right--
	}

	return true
}

// Only ASCII letters and digits count, and case is ignored
type linePalindrome struct{}

func (p linePalindrome) _isAlphanumeric(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9')
}

func (p linePalindrome) isPalindrome(s string) bool {
	cleaned := []rune{}

	for _, ch := range s {
		if p._isAlphanumeric(ch) {
			cleaned = append(cleaned, ch)
		}
	}

	cleaned = []rune(strings.ToLower(string(cleaned)))
	reversed := slices.Clone(cleaned)

	slices.Reverse(reversed)

	return slices.Equal(reversed, cleaned)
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
