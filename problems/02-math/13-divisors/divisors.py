def divisors_with_brute_force(n):
    return [i for i in range(1, n + 1) if n % i == 0]


def divisors_with_sqrt(n):
    result = []
    i = 1

    while i <= n // i:
        if n % i == 0:
            result.append(i)

            if n // i != i:
                result.append(n // i)

        i += 1

    return sorted(result)


def main():
    n = int(input(">> "))

    print(divisors_with_brute_force(n))
    print(divisors_with_sqrt(n))


if __name__ == "__main__":
    main()
