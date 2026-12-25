def count_all_digits(n):
    n = abs(n)

    if n == 0:
        return 1

    counter = 0

    while n > 0:
        n //= 10
        counter += 1

    return counter


def main():
    n = int(input(">> "))

    print(count_all_digits(n))


if __name__ == "__main__":
    main()
