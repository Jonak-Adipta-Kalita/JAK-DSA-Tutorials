def is_palindrome_word(s):
    # TODO

    return False


class LinePalindrome:
    # Only ASCII letters and digits count, and case is ignored

    def is_palindrome(self, s):
        # TODO
        return False


def main():
    words = input("Single Word >> ").split()

    print(is_palindrome_word(words[0] if words else ""))

    s = input("Full Sentence >> ")

    print(LinePalindrome().is_palindrome(s))


if __name__ == "__main__":
    main()
