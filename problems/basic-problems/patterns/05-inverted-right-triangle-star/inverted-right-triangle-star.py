def main():
    n = int(input(">> "))

    for i in range(n):
        for j in range(1, n - i + 1):
            print("*", end="")
        print()


if __name__ == "__main__":
    main()
