def is_palindrome(s, left=0, right=None):
    if right is None:
        right = len(s) - 1

    if left >= right:
        return True

    if s[left] != s[right]:
        return False

    return is_palindrome(s, left + 1, right - 1)


def main():
    s = input(">> ")

    print(is_palindrome(s))


if __name__ == "__main__":
    main()
