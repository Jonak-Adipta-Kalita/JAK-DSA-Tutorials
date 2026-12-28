# Bubble Sort
- Compare **neighbours**, swap if the left one is larger
- After each pass, the largest remaining Element is at its correct position at the end
- If a full pass makes **no swap**, the list is sorted -> stop

## Pseudocode
```
function bubble_sort(list):
    n = length(list)
    for i = 0 to n - 2:
        swapped = false
        for j = 0 to n - i - 2:
            if list[j] > list[j + 1]:
                swap list[j] and list[j + 1]
                swapped = true
        if not swapped: break

    return list
```

## Example
- Given: `l = 5, 6, 4, 1, 3, 2`

| Pass | List after the pass | Fixed at the end |
|---|---|---|
| 1 | `5, 4, 1, 3, 2, 6` | `6` |
| 2 | `4, 1, 3, 2, 5, 6` | `5, 6` |
| 3 | `1, 3, 2, 4, 5, 6` | `4, 5, 6` |
| 4 | `1, 2, 3, 4, 5, 6` | `3, 4, 5, 6` |
| 5 | no swap -> **stop** | |

## Runtime Complexity
- **Worst Case** (`l = 6, 5, 4, 3, 2, 1`): comparisons $= \sum^{n-1}_{i=1} i = \frac{1}{2}n(n-1)$ = $\boxed{\mathcal{O}(n^2)}$
- **Best Case** (already sorted): one pass of $n-1$ comparisons = $\boxed{\mathcal{O}(n)}$

## Properties
- In-place, Space: $\mathcal{O}(1)$
- Stable: only *strictly larger* values are swapped
