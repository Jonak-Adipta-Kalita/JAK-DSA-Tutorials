def gcd(a, b):
    a, b = abs(a), abs(b)

    while a > 0 and b > 0:
        if a > b:
            a %= b
        else:
            b %= a

    return b if a == 0 else a


def main():
    a, b = map(int, input(">> ").split())

    print(gcd(a, b))


if __name__ == "__main__":
    main()
