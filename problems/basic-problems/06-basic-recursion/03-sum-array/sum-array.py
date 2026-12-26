def sum_array(a, last_index=None):
    if last_index is None:
        last_index = len(a) - 1

    if last_index < 0:
        return 0

    return a[last_index] + sum_array(a, last_index - 1)


def main():
    a = list(map(int, input(">> ").split()))

    print(sum_array(a))


if __name__ == "__main__":
    main()
