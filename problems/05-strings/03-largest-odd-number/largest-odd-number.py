def largest_odd_number(s):
    i, j = 0, len(s) - 1

    while j >= 0:
        if int(s[j]) % 2 != 0:
            break

        j -= 1

    while i <= j:
        if s[i] != "0":
            break

        i += 1

    return s[i : j - i + 1]


def main():
    s = input(">> ")

    print(largest_odd_number(s))


if __name__ == "__main__":
    main()
