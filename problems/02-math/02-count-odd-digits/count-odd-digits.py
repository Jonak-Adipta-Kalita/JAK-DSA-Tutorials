def count_odd_digits(n):
    n = abs(n)
    counter = 0

    while n > 0:
        if (n % 10) % 2 != 0:
            counter += 1
        n //= 10

    return counter


def main():
    n = int(input(">> "))

    print(count_odd_digits(n))


if __name__ == "__main__":
    main()
