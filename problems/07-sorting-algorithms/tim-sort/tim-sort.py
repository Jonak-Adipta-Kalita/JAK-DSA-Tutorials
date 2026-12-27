RUN = 4


def insertion_sort(a, low, high):
    for i in range(low + 1, high + 1):
        key = a[i]
        j = i - 1
        print(f"  key = {key}")

        while j >= low and a[j] > key:
            a[j + 1] = a[j]
            print(f"    shift {a[j]:<3} {a[low:high + 1]}")
            j -= 1

        a[j + 1] = key
        print(f"    drop {key:<4} {a[low:high + 1]}")


def merge(left, right):
    res = []
    i = 0
    j = 0

    while i < len(left) and j < len(right):
        if left[i] <= right[j]:
            print(f"    {left[i]} <= {right[j]}, take {left[i]} from left")
            res.append(left[i])
            i += 1
        else:
            print(f"    {left[i]} > {right[j]}, take {right[j]} from right")
            res.append(right[j])
            j += 1

    rest = left[i:] + right[j:]
    if rest:
        print(f"    add the rest: {rest}")
    res.extend(rest)
    return res


def tim_sort(a):
    n = len(a)

    print("STEP 1: sort each run")
    for low in range(0, n, RUN):
        high = min(low + RUN - 1, n - 1)
        print(f"\nrun {low} to {high}: {a[low:high + 1]}")
        insertion_sort(a, low, high)

    print("\nSTEP 2: merge the runs")
    size = RUN
    while size < n:
        print(f"\nchunk size {size}")

        for low in range(0, n, 2 * size):
            mid = low + size
            end = low + 2 * size

            left = a[low:mid]
            right = a[mid:end]

            if not right:
                print(f"  {left} has no partner, leave it")
                continue

            print(f"  merging {left} + {right}")
            a[low:end] = merge(left, right)
            print(f"  result: {a[low:end]}")

        size *= 2


a = [54, 23, 32, 45, 8, 4, 54, 5]
print("start:", a, "\n")
tim_sort(a)
print("\nsorted:", a)
