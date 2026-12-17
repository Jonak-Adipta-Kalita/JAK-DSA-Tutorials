# Bubble Sort
- Start from the 0 Index
- Check next index:
    - if `n` index is larger than `n + 1` index, Swap the values
    - if not, then let it be and move to the `n + 1` index as the base index
- Repeat

## Pseudocode
```
function bubble_sort(list):
    for i = 0 to length(list):
        for j = 0 to length(list) - i - 1:
            if list[j] > list[j + 1]:
                swap elements
    
    return list
```

- On each iteration of the outer loop, the largest remaining Element is placed in its correct position at the end

## Example
- Given: `l = 5, 6, 4, 1, 3, 2`

- Iterations are as:
    - `l = 5, 6, 4, 1, 3, 2`
    - `l = 5, 4, 6, 1, 3, 2`
    - `l = 5, 4, 1, 6, 3, 2`
    - `l = 5, 4, 1, 3, 6, 2`
    - `l = 5, 4, 1, 3, 2, 6`

    - Now, we aren't gonna check the Last Index, as its at the correct position
    - `l = 4, 5, 1, 3, 2, 6`
    - `l = 4, 1, 5, 3, 2, 6`
    - `l = 4, 1, 3, 5, 2, 6`
    - `l = 4, 1, 3, 2, 5, 6`

    - Not gonna check the Last 2 Indices
    - `l = 1, 4, 3, 2, 5, 6`
    - `l = 1, 3, 4, 2, 5, 6`
    - `l = 1, 3, 2, 4, 5, 6`

    - Not gonna check the Last 3 Indices
    - `l = 1, 3, 2, 4, 5, 6`
    - `l = 1, 2, 3, 4, 5, 6`

    - Not gonna check the Last 4 Indices
    - `l = 1, 2, 3, 4, 5, 6`

## Worst Case Runtime Complexity
- Worst case would be something like `l = 6, 5, 4, 3, 2, 1`

- For the `if statement` and the `swap`, `2 P.O.`
- For the Loops: $\sum^n_{i=1} (n-i) = \frac{1}{2}n(n-1)$

- Total: $2 \times \frac{1}{2}n(n-1) = n(n-1) = n^2 - n$ = $\boxed{\mathcal{O}(n^2)}$