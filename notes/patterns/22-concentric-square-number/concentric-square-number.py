def main():
    n = int(input(">> "))

    size = 2 * n - 1

    for i in range(size):
        for j in range(size):
            layer = min(i, j, size - 1 - i, size - 1 - j)
            print(n - layer, end="")
        print()


if __name__ == "__main__":
    main()
