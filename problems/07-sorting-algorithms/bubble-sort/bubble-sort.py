a = [54, 23, 32, 45, 8, 4, 54, 5]

for i in range(len(a)):
    to_swap = False
    for j in range(len(a) - i - 1):
        if a[j] > a[j + 1]:
            a[j], a[j + 1] = a[j + 1], a[j]
            to_swap = True
        print(a)
    if not to_swap:
        break
    print()
