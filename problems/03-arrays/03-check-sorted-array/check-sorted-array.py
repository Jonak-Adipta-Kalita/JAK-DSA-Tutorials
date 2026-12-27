def is_sorted(a):
    for i in range(len(a) - 1):
        if a[i] > a[i + 1]:
            return False

    return True


def main():
    a = list(map(int, input(">> ").split()))

    print(is_sorted(a))


if __name__ == "__main__":
    main()
