def is_perfect(n):
    if n < 2:
        return False

    total = 1
    i = 2

    while i <= n // i:
        if n % i == 0:
            total += i

            if n // i != i:
                total += n // i

        i += 1

    return total == n


def main():
    n = int(input(">> "))

    print(is_perfect(n))


if __name__ == "__main__":
    main()
