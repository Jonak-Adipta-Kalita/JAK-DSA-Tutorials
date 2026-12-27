a = [54, 23, 32, 45, 8, 4, 54, 5]

for i in range(len(a) - 1):
    smallest_i = i
    for j in range(i + 1, len(a)):
        if a[j] < a[smallest_i]:
            smallest_i = j
        print(a)

    a[smallest_i], a[i] = a[i], a[smallest_i]
    print()
