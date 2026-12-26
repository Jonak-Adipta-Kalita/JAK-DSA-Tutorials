def reverse_array_with_new_array(a):
    if len(a) <= 0:
        return

    reversed = []

    for i in range(len(a) - 1, -1, -1):
        reversed.append(a[i])

    a[:] = reversed


def reverse_array_in_place(a):
    for i in range(0, len(a) // 2):
        j = len(a) - 1 - i
        a[i], a[j] = a[j], a[i]


def main():
    a = list(map(int, input(">> ").split()))

    reverse_array_with_new_array(a)
    print(a)

    reverse_array_in_place(a)
    print(a)


if __name__ == "__main__":
    main()
