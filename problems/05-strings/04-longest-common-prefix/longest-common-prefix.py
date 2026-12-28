def longest_common_prefix_bruteforce(words):
    if not words:
        return ""

    words.sort()

    first, last = words[0], words[-1]

    length = 0
    while length < len(first) and length < len(last) and first[length] == last[length]:
        length += 1

    return first[:length]


def longest_common_prefix_optimal(words):
    if not words:
        return ""

    first = words[0]

    for i in range(len(first)):
        for row in range(1, len(words)):
            if i >= len(words[row]) or words[row][i] != first[i]:
                return first[:i]

    return first


def main():
    words = input(">> ").split()

    print(longest_common_prefix_bruteforce(words))
    print(longest_common_prefix_optimal(words))


if __name__ == "__main__":
    main()
