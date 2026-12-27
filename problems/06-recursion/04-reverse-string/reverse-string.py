def reverse_chars(chars, left, right):
    if left >= right:
        return

    chars[left], chars[right] = chars[right], chars[left]

    reverse_chars(chars, left + 1, right - 1)


def reverse_string(s):
    chars = list(s)
    reverse_chars(chars, 0, len(chars) - 1)
    return "".join(chars)


def main():
    s = input(">> ")

    print(reverse_string(s))


if __name__ == "__main__":
    main()
