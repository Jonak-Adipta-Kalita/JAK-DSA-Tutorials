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
	chars := []rune(s)
	left, right := 0, len(chars)-1

	for left < right {
		if chars[left] != chars[right] {
			return false
		}

		left++
		right--
	}

	return true
}

// Only ASCII letters and digits count, and case is ignored
type linePalindrome struct{}

func (linePalindrome) isAlphaNumeric(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9')
}

func (p linePalindrome) isPalindrome(s string) bool {
	cleaned := []rune{}

	for _, ch := range s {
		if p.isAlphaNumeric(ch) {
			cleaned = append(cleaned, ch)
		}
	}

	lowered := []rune(strings.ToLower(string(cleaned)))
	reversed := slices.Clone(lowered)
	slices.Reverse(reversed)

	return slices.Equal(lowered, reversed)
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
