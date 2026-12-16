def partition(a, low, high, pad):
    pivot = a[high]
    i = low - 1
    print(f"{pad}partition {a[low:high + 1]}  pivot = {pivot}")

    for j in range(low, high):
        if a[j] < pivot:
            i += 1
            a[i], a[j] = a[j], a[i]
            print(f"{pad}  j={j} i={i}  {a[i]} < {pivot}, swap  {a}")
        else:
            print(f"{pad}  j={j} i={i}  {a[j]} >= {pivot}, skip  {a}")

    a[i + 1], a[high] = a[high], a[i + 1]
    print(f"{pad}  pivot={pivot} goes to index {i + 1}  {a}")
    return i + 1


def quick_sort(a, low, high, depth=0):
    if low >= high:
        return

    pad = "  " * depth
    i = partition(a, low, high, pad)

    print(f"{pad}  left: {a[low:i]} right: {a[i + 1:high + 1]}\n")

    quick_sort(a, low, i - 1, depth + 1)
    quick_sort(a, i + 1, high, depth + 1)


a = [54, 23, 32, 45, 8, 4, 54, 5]
quick_sort(a, 0, len(a) - 1)

print("sorted:", a)
