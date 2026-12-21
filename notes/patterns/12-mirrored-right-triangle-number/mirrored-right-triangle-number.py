def main():
    n = int(input(">> "))

    for i in range(n):
        spaces = " " * (2 * (n - i - 1))

        for j in range(1, i + 2):
            print(j, end="")

        print(spaces, end="")

        for j in range(i + 1, 0, -1):
            print(j, end="")

        print()


if __name__ == "__main__":
    main()
