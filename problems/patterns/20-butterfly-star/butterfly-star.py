def main():
    n = int(input(">> "))

    for i in range(n):
        stars = "*" * (i + 1)
        spaces = " " * (2 * (n - i - 1))

        print(stars + spaces + stars)

    for i in range(1, n):
        stars = "*" * (n - i)
        spaces = " " * (2 * i)

        print(stars + spaces + stars)


if __name__ == "__main__":
    main()
