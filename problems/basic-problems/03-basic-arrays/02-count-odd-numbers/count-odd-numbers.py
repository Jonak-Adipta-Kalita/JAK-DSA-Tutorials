def count_odd(a):
    count = 0

    for num in a:
        if num % 2 != 0:
            count += 1

    return count


def main():
    a = list(map(int, input(">> ").split()))

    print(count_odd(a))


if __name__ == "__main__":
    main()
