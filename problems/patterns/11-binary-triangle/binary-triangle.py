def main():
    n = int(input(">> "))

    for i in range(n):
        for j in range(i + 1):
            print((i + j + 1) % 2, end="")
        print()


if __name__ == "__main__":
    main()
