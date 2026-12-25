def lcm(a, b):
    if a == 0 or b == 0:
        return 0

    x, y = abs(a), abs(b)

    while x > 0 and y > 0:
        if x > y:
            x %= y
        else:
            y %= x

    gcd = y if x == 0 else x

    return abs(a) // gcd * abs(b)


def main():
    a, b = map(int, input(">> ").split())

    print(lcm(a, b))


if __name__ == "__main__":
    main()
