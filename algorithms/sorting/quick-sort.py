def partition(a, low, high):
    pivot = a[high]
    i = low - 1

    for j in range(low, high):
        if a[j] < pivot:
            i += 1
            a[i], a[j] = a[j], a[i]

    a[i + 1], a[high] = a[high], a[i + 1]
    return i + 1


def quick_sort(a, low, high):
    if low >= high:
        return

    i = partition(a, low, high)

    quick_sort(a, low, i - 1)
    quick_sort(a, i + 1, high)


a = [54, 23, 32, 45, 8, 4, 54, 5]
quick_sort(a, 0, len(a) - 1)

print(a)
