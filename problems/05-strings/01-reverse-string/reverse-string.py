def reverse_string(s):
    s = list(s)
    left = 0
    right = len(s) - 1

    while left < right:
        s[left], s[right] = s[right], s[left]
        left += 1
        right -= 1

    return "".join(s)


def main():
    s = input(">> ")

    print(reverse_string(s))


if __name__ == "__main__":
    main()
