def sum_highest_lowest_frequency(a):
    if not a:
        return -1

    frequencies = {}

    for i in a:
        frequencies[i] = frequencies.get(i, 0) + 1

    return max(frequencies.values()) + min(frequencies.values())


def main():
    a = list(map(int, input(">> ").split()))

    print(sum_highest_lowest_frequency(a))


if __name__ == "__main__":
    main()
