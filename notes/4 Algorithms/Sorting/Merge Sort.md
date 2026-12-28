# Merge Sort
- Divide the list into two halves
- Keep dividing each half until every part has `1` Element (a single Element is already sorted)
- Merge the parts back together in sorted order:
    - Compare the front of the left part with the front of the right part
    - Take the smaller one, put it in the result, move forward in that part
- Repeat until everything is merged

## Pseudocode
```
function merge_sort(list):
    if length(list) <= 1:
        return list

    mid = length(list) / 2
    left = merge_sort(list[0 -> mid])
    right = merge_sort(list[mid -> end])

    return merge(left, right)

function merge(left, right):
    result = []
    i = 0
    j = 0

    while i < length(left) and j < length(right):
        if left[i] <= right[j]:
            append left[i] to result
            i = i + 1
        else:
            append right[j] to result
            j = j + 1

    append the remaining Elements of left to result
    append the remaining Elements of right to result

    return result
```

- Divide and Conquer: the sorting work really happens in `merge`, merging two already sorted lists is easy
- Uses `<=` in the comparison so that equal values keep their order (this is what makes it Stable)

## Example
- Given: `l = 5, 6, 4, 1, 3, 2`

- Dividing:
    - `5, 6, 4, 1, 3, 2` → `5, 6, 4` and `1, 3, 2`
    - `5, 6, 4` → `5` and `6, 4`
    - `6, 4` → `6` and `4`
    - `1, 3, 2` → `1` and `3, 2`
    - `3, 2` → `3` and `2`

- Merging:
    - `6` and `4` → `4, 6`
    - `5` and `4, 6` → `4, 5, 6`
    - `3` and `2` → `2, 3`
    - `1` and `2, 3` → `1, 2, 3`

    - Final merge: `4, 5, 6` and `1, 2, 3`
    - `4` vs `1` → take `1`, `result = 1`
    - `4` vs `2` → take `2`, `result = 1, 2`
    - `4` vs `3` → take `3`, `result = 1, 2, 3`
    - Right part is empty, append the rest of left
    - `l = 1, 2, 3, 4, 5, 6`

## Runtime Complexity
- No real "worst case" or "best case", it does the same work for any input

- Dividing: the list is halved each time, so there are $\log_2 n$ levels
- Merging: on every level, all `n` Elements are looked at once, so `n` work per level
- Recurrence: $T(n) = 2T(\frac{n}{2}) + n$

- Total: $n \times \log_2 n$ = $\boxed{\mathcal{O}(n \log n)}$

## Properties
- Not in-place (needs extra lists while merging), Space: $\mathcal{O}(n)$
- Stable
- Predictable, always $\mathcal{O}(n \log n)$, but uses extra memory (unlike Quick Sort)
