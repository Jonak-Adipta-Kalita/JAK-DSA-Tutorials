def largest_digit(n):
    n = abs(n)
    largest = 0

    while n > 0:
        largest = max(largest, n % 10)
        n //= 10

    return largest


def main():
    n = int(input(">> "))

    print(largest_digit(n))


if __name__ == "__main__":
    main()
