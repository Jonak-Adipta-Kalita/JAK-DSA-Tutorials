# Insertion Sort
- Start from the 1 Index (the 0 Index alone is already a sorted part)
- Take the value at the base index `i` as the `key`
- Compare `key` with the values on its left (the sorted part):
    - if the left value is larger than `key`, shift the left value one step to the right
    - if not, stop, `key` goes right here
- Place `key` in the gap, move to `i + 1` as the new base index
- Repeat

## Pseudocode
```
function insertion_sort(list):
    for i = 1 to length(list) - 1:
        key = list[i]
        j = i - 1
        while j >= 0 and list[j] > key:
            list[j + 1] = list[j]
            j = j - 1
        list[j + 1] = key

    return list
```

- On each iteration of the outer loop, the first `i + 1` Elements are sorted among themselves, but they are not necessarily at their final positions yet (unlike [[Bubble Sort]] and [[Selection Sort]])
- Shifts values instead of swapping, so fewer writes than doing a full swap each time

## Example
- Given: `l = 5, 6, 4, 1, 3, 2`

- Iterations are as:
    - `i = 1`: `key = 6`, `5 > 6`? No, stays
    - `l = 5, 6, 4, 1, 3, 2`

    - Now, the first 2 Indices are sorted among themselves
    - `i = 2`: `key = 4`, shift `6`, shift `5`, place `4` at index 0
    - `l = 4, 5, 6, 1, 3, 2`

    - First 3 Indices are sorted
    - `i = 3`: `key = 1`, shift `6`, `5`, `4`, place `1` at index 0
    - `l = 1, 4, 5, 6, 3, 2`

    - First 4 Indices are sorted
    - `i = 4`: `key = 3`, shift `6`, `5`, `4`, place `3` at index 1
    - `l = 1, 3, 4, 5, 6, 2`

    - First 5 Indices are sorted
    - `i = 5`: `key = 2`, shift `6`, `5`, `4`, `3`, place `2` at index 1
    - `l = 1, 2, 3, 4, 5, 6`

## Worst Case Runtime Complexity
- Worst case would be something like `l = 6, 5, 4, 3, 2, 1`, every `key` has to travel all the way to the front

- For the `comparison` and the `shift`, `2 P.O.`
- For the Loops: $\sum^{n-1}_{i=1} i = \frac{1}{2}n(n-1)$

- Total: $2 \times \frac{1}{2}n(n-1) = n(n-1) = n^2 - n$ = $\boxed{\mathcal{O}(n^2)}$

## Best Case Runtime Complexity
- Best case would be an already sorted list, `l = 1, 2, 3, 4, 5, 6`

- The `while loop` stops right after the first comparison, so only `1` comparison per outer iteration
- Total: $n - 1$ = $\boxed{\mathcal{O}(n)}$

## Properties
- In-place (no extra list needed), Space: $\mathcal{O}(1)$
- Stable: we only shift values that are strictly larger than `key`, so equal values never jump over each other
- Very fast on small or nearly sorted lists (unlike Selection Sort, which always does the same work)
