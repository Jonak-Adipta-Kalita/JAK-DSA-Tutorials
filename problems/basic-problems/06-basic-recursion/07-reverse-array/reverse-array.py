def reverse_array(a, left=0, right=None):
    if right is None:
        right = len(a) - 1

    if left >= right:
        return a

    a[left], a[right] = a[right], a[left]

    return reverse_array(a, left + 1, right - 1)


def main():
    a = list(map(int, input(">> ").split()))

    print(reverse_array(a))


if __name__ == "__main__":
    main()
