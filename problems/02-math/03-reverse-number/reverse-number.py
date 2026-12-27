def reverse_number(n):
    num = abs(n)
    rev_num = 0

    while num > 0:
        rev_num = rev_num * 10 + num % 10
        num //= 10

    return -rev_num if n < 0 else rev_num


def main():
    n = int(input(">> "))

    print(reverse_number(n))


if __name__ == "__main__":
    main()
