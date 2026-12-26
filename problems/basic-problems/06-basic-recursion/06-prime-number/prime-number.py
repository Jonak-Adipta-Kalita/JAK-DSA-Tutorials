def is_prime(n, x=2):
    if n <= 1:
        return False

    if x * x > n:
        return True

    if n % x == 0:
        return False

    return is_prime(n, x + 1)


def main():
    n = int(input(">> "))

    print(is_prime(n))


if __name__ == "__main__":
    main()
