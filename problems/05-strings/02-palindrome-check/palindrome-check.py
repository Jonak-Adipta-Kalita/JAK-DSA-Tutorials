def is_palindrome_word(s):
    left, right = 0, len(s) - 1

    while left < right:
        if s[left] != s[right]:
            return False

        left += 1
        right -= 1

    return True


class LinePalindrome:
    # Only ASCII letters and digits count, and case is ignored

    def _is_alphanumeric(self, ch):
        return ch.isascii() and ch.isalnum()

    def is_palindrome(self, s):
        cleaned = "".join(ch.lower() for ch in s if self._is_alphanumeric(ch))

        return cleaned == cleaned[::-1]


def main():
    words = input("Single Word >> ").split()

    print(is_palindrome_word(words[0] if words else ""))

    s = input("Full Sentence >> ")

    print(LinePalindrome().is_palindrome(s))


if __name__ == "__main__":
    main()
