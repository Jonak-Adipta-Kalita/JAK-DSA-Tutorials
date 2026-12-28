# Selection Sort
- Start from the 0 Index, treat it as the base index `i`
- Look through the rest of the list (`i` to the end) and find the **smallest** value
- Swap the smallest value with the value at index `i`
- Move to `i + 1` as the new base index
- Repeat

## Pseudocode
```
function selection_sort(list):
    for i = 0 to length(list) - 2:
        min_index = i
        for j = i + 1 to length(list) - 1:
            if list[j] < list[min_index]:
                min_index = j
        swap list[i] and list[min_index]

    return list
```

- On each iteration of the outer loop, the smallest remaining Element is placed at the front of the unsorted part, which is its correct position
- Only **one swap** per outer iteration, compared to Bubble Sort's many swaps

## Example
- Given: `l = 5, 6, 4, 1, 3, 2`

- Iterations are as:
    - `i = 0`: smallest of `5, 6, 4, 1, 3, 2` is `1`, swap with index 0
    - `l = 1, 6, 4, 5, 3, 2`

    - Now, we aren't gonna check the First Index, as its at the correct position
    - `i = 1`: smallest of `6, 4, 5, 3, 2` is `2`, swap with index 1
    - `l = 1, 2, 4, 5, 3, 6`

    - Not gonna check the First 2 Indices
    - `i = 2`: smallest of `4, 5, 3, 6` is `3`, swap with index 2
    - `l = 1, 2, 3, 5, 4, 6`

    - Not gonna check the First 3 Indices
    - `i = 3`: smallest of `5, 4, 6` is `4`, swap with index 3
    - `l = 1, 2, 3, 4, 5, 6`

    - Not gonna check the First 4 Indices
    - `i = 4`: smallest of `5, 6` is `5`, already at index 4, no swap
    - `l = 1, 2, 3, 4, 5, 6`

    - Last Index is automatically correct

## Runtime Complexity
- Unlike [[Bubble Sort]], there is no real "worst case" or "best case", it does the same number of comparisons for any input (even an already sorted list)

- For the `if statement` (comparison), `1 P.O.`, runs for the Loops: $\sum^{n-1}_{i=0} (n-i-1) = \frac{1}{2}n(n-1)$
- For the `swap`, at most `1` per outer iteration, so at most `n - 1` swaps

- Total: $\frac{1}{2}n(n-1) + (n-1) = \frac{1}{2}n^2 + \frac{1}{2}n - 1$ = $\boxed{\mathcal{O}(n^2)}$

## Properties
- In-place (no extra list needed), Space: $\mathcal{O}(1)$
- Not Stable: equal values may change their relative order because of the long-distance swap
    - e.g. `l = 3a, 3b, 1` → `l = 1, 3b, 3a`
