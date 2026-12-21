def main():
    n = int(input(">> "))

    for i in range(n):
        stars = "*" * (2 * (n - i) - 1)
        spaces = " " * (i + 1)

        print(spaces, stars, spaces)


if __name__ == "__main__":
    main()
