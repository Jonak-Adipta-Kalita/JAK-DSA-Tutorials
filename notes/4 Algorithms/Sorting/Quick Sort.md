# Quick Sort
- Pick a `pivot` (here, the Last Element)
- Partition the list around the pivot:
    - all values smaller than the pivot go to its left
    - all values larger than the pivot go to its right
- Now the pivot is at its correct position
- Repeat the same for the left part and the right part separately

## Pseudocode
```
function quick_sort(list, low, high):
    if low < high:
        p = partition(list, low, high)
        quick_sort(list, low, p - 1)
        quick_sort(list, p + 1, high)

function partition(list, low, high):
    pivot = list[high]
    i = low - 1

    for j = low to high - 1:
        if list[j] < pivot:
            i = i + 1
            swap list[i] and list[j]

    swap list[i + 1] and list[high]
    return i + 1
```

- `i` marks the end of the "smaller than pivot" section, `j` scans through the list
- On each call of `partition`, exactly one Element (the pivot) is placed in its correct position

## Example
- Given: `l = 5, 6, 4, 1, 3, 2`

- Partition 1, `pivot = 2`:
    - `5, 6, 4` are not smaller than `2`, skip
    - `1` is smaller, swap it to the front
    - `l = 1, 6, 4, 5, 3, 2`
    - `3` is not smaller, skip
    - Swap pivot into place (right after the smaller section)
    - `l = 1, 2, 4, 5, 3, 6`

    - Now, `2` is at its correct position, `1` on its left is alone (done)
    - Continue with the right part `4, 5, 3, 6`

- Partition 2, `pivot = 6`:
    - `4, 5, 3` are all smaller, they stay in place
    - `l = 1, 2, 4, 5, 3, 6`

    - Now, `6` is at its correct position
    - Continue with `4, 5, 3`

- Partition 3, `pivot = 3`:
    - `4, 5` are not smaller, skip
    - Swap pivot into place
    - `l = 1, 2, 3, 5, 4, 6`

    - Now, `3` is at its correct position
    - Continue with `5, 4`

- Partition 4, `pivot = 4`:
    - `5` is not smaller, skip
    - Swap pivot into place
    - `l = 1, 2, 3, 4, 5, 6`

## Worst Case Runtime Complexity
- Worst case would be an already sorted list like `l = 1, 2, 3, 4, 5, 6` (with the Last Element as pivot)
- The pivot is always the largest, so the split is `n - 1` and `0`, instead of two halves

- Each `partition` call costs `n` comparisons, and the list only shrinks by `1` each time
- Recurrence: $T(n) = T(n-1) + n$
- Total: $n + (n-1) + ... + 1 = \frac{1}{2}n(n+1)$ = $\boxed{\mathcal{O}(n^2)}$

## Best / Average Case Runtime Complexity
- Best case is when the pivot lands in the middle every time, two equal halves
- Same as Merge Sort: $\log_2 n$ levels, `n` work per level
- Recurrence: $T(n) = 2T(\frac{n}{2}) + n$ = $\boxed{\mathcal{O}(n \log n)}$

## Properties
- In-place (only swaps inside the list), Space: $\mathcal{O}(\log n)$ for the recursion stack on average, $\mathcal{O}(n)$ in the worst case
- Not Stable: the swaps can move equal values past each other
- Usually faster than Merge Sort in practice (less memory, cache friendly), but the worst case is real
    - Picking a random pivot, or the median of first/middle/last, makes the worst case very unlikely
