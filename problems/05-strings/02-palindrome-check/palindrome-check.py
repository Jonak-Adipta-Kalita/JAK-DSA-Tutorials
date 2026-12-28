def is_palindrome_word(s):
    left, right = 0, len(s) - 1

    while left < right:
        if s[left] != s[right]:
            return False

        left += 1
        right -= 1

    return True


def is_palindrome_line(s: str):
    # Only ASCII letters and digits count, and case is ignored
    cleaned = "".join([ch.lower() for ch in s if ch.isalnum()])

    return cleaned == cleaned[::-1]


def main():
    words = input("Single Word >> ").split()

    print(is_palindrome_word(words[0] if words else ""))

    s = input("Full Sentence >> ")

    print(is_palindrome_line(s))


if __name__ == "__main__":
    main()
