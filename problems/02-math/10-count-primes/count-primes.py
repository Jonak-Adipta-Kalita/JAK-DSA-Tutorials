# I am only gonna implement the Sieve of Eratosthenes, no reason in implementing the divisor b.s. ;-;


def count_primes(n):
    if (n < 2):
        return []

    is_prime_marked = [True] * (n + 1)
    is_prime_marked[0] = False
    is_prime_marked[1] = False

    for i in range(2, n + 1):
        if not is_prime_marked[i]:
            continue

        for j in range(i, n//i + 1):
            multiple = i * j
            is_prime_marked[multiple] = False

    primes = []

    for i in range(2, n+1):
        if is_prime_marked[i]:
            primes.append(i)

    return primes


def main():
    n = int(input(">> "))

    print(count_primes(n))


if __name__ == "__main__":
    main()
