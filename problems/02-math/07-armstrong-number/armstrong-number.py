def is_armstrong(n):
    if n < 0:
        return False

    digits = len(str(n))
    temp = n
    total = 0

    while temp > 0:
        total += (temp % 10) ** digits
        temp //= 10

    return total == n


def main():
    n = int(input(">> "))

    print(is_armstrong(n))


if __name__ == "__main__":
    main()
