def sum_first_n(n):
    if n <= 0:
        return 0

    return n + sum_first_n(n - 1)


def main():
    n = int(input(">> "))

    print(sum_first_n(n))


if __name__ == "__main__":
    main()
