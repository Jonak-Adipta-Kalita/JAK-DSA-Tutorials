def highest_occurring(a):
    frequencies = {}

    for i in a:
        frequencies[i] = frequencies.get(i, 0) + 1

    highestKey = 0
    highestVal = 0
    for key, val in frequencies.items():
        if val > highestVal or (val == highestVal and key < highestKey):
            highestVal = val
            highestKey = key

    return highestKey


def main():
    a = list(map(int, input(">> ").split()))

    print(highest_occurring(a))


if __name__ == "__main__":
    main()
