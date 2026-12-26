# I am only gonna implement the Sieve of Eratosthenes, no reason in implementing the divisor b.s. ;-;


def count_primes(n):
    if (n < 2):
        return []

    isPrimeMarked = [True] * (n + 1)
    isPrimeMarked[0] = False
    isPrimeMarked[1] = False

    for i in range(2, n + 1):
        if not isPrimeMarked[i]:
            continue

        for j in range(i, n//i + 1):
            multiple = i * j
            isPrimeMarked[multiple] = False

    primes = []

    for i in range(2, n+1):
        if isPrimeMarked[i]:
            primes.append(i)

    return primes


def main():
    n = int(input(">> "))

    print(count_primes(n))


if __name__ == "__main__":
    main()
