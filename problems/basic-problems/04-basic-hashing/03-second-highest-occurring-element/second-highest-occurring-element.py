def second_highest_occurring(a):
    frequencies = {}

    for i in a:
        frequencies[i] = frequencies.get(i, 0) + 1

    highest_key, highest_val = -1, 0
    second_key, second_val = -1, 0
    for key, val in frequencies.items():
        if val > highest_val:
            second_key, second_val = highest_key, highest_val
            highest_key, highest_val = key, val
        elif val == highest_val:
            highest_key = min(highest_key, key)
        elif val > second_val or (val == second_val and key < second_key):
            second_key, second_val = key, val

    return second_key


def main():
    a = list(map(int, input(">> ").split()))

    print(second_highest_occurring(a))


if __name__ == "__main__":
    main()
