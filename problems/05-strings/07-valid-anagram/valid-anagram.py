def is_anagram_bruteforce(s, t):
    # Sort s & t and check if they are equal

    if len(s) != len(t):
        return False

    return sorted(s) == sorted(t)


def is_anagram_optimal(s, t):
    # Add the frequencies of chars in "s" and then subtract that of "t", and check if any frequency is non-zero

    if len(s) != len(t):
        return False

    frequencies = {}

    for it in s:
        frequencies[it] = frequencies.get(it, 0) + 1

    for it in t:
        frequencies[it] = frequencies.get(it, 0) - 1

    for it in frequencies.values():
        if it != 0:
            return False

    return True


def main():
    s, t = input(">> ").split()

    print(is_anagram_bruteforce(s, t))
    print(is_anagram_optimal(s, t))


if __name__ == "__main__":
    main()
