def factorial(n):
    val = 1

    for i in range(2, n + 1):
        val *= i

    return val


def main():
    n = int(input(">> "))

    print(factorial(n))


if __name__ == "__main__":
    main()
