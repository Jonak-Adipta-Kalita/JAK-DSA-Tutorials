def is_prime(n):
    if n < 2:
        return False

    i = 2

    while i <= n // i:
        if n % i == 0:
            return False

        i += 1

    return True


def main():
    n = int(input(">> "))

    print(is_prime(n))


if __name__ == "__main__":
    main()
