def merge(left: list, right: list) -> list:
    res = []
    i = 0
    j = 0

    print(f"\nmerging {left} + {right}")

    while i < len(left) and j < len(right):
        if left[i] <= right[j]:
            res.append(left[i])
            i += 1
        else:
            res.append(right[j])
            j += 1

        print(f"  i={i}  j={j}  result={res}")

    res.extend(left[i:])
    res.extend(right[j:])

    print(f"  done: {res}")
    print()

    return res


def merge_sort(a):
    print("splitting", a)

    if len(a) <= 1:
        return a

    mid_index = len(a) // 2

    left = merge_sort(a[:mid_index])
    right = merge_sort(a[mid_index:])

    return merge(left, right)


print(merge_sort([54, 23, 32, 45, 8, 4, 54, 5]))
