def sum_array(a):
    sum = 0

    for i in a:
        sum += i

    return sum


def main():
    a = list(map(int, input(">> ").split()))

    print(sum_array(a))


if __name__ == "__main__":
    main()
