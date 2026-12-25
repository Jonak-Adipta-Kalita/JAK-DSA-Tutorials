def is_palindrome(n):
    if n < 0:
        return False

    original = n
    rev_num = 0

    while n > 0:
        rev_num = rev_num * 10 + n % 10
        n //= 10

    return rev_num == original


def main():
    n = int(input(">> "))

    print(is_palindrome(n))


if __name__ == "__main__":
    main()
