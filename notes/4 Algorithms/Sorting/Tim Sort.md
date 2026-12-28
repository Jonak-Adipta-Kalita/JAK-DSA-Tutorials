# Tim Sort
- A **hybrid** of [[Insertion Sort]] and [[Merge Sort]]
- Idea: real-world data is often partially sorted already, so use that
- Find small sorted parts called `runs`:
    - a `run` is a stretch that is already ascending (or strictly descending, which gets reversed)
    - if a `run` is shorter than `minrun`, extend it using Insertion Sort
- Merge the `runs` together, like Merge Sort
- Repeat until only `1` run is left

## Pseudocode
```
function tim_sort(list):
    minrun = compute_minrun(length(list))
    runs = []
    i = 0

    while i < length(list):
        run_end = find_run(list, i)       // reverses it if strictly descending

        if run_end - i < minrun:
            run_end = min(i + minrun, length(list))
            insertion_sort(list[i -> run_end])

        push list[i -> run_end] to runs
        merge runs until the stack rules hold
        i = run_end

    merge all remaining runs
    return list

function compute_minrun(n):
    r = 0
    while n >= 64:
        r = r | (n & 1)
        n = n / 2
    return n + r
```

- `minrun` is chosen between `32` and `64`, so that `n / minrun` is close to a power of `2` (this keeps the merges balanced)
- Stack rules (for the top 3 runs `Z, Y, X`, `X` being the top):
    - `|Z| > |Y| + |X|`
    - `|Y| > |X|`
    - if broken, merge `Y` with the smaller of `Z` and `X`. This avoids merging a huge run with a tiny one
- Only strictly descending runs are reversed, so equal values never change order (keeps it Stable)
- Real implementations also use **galloping mode** in `merge`: if one run keeps winning, binary search ahead instead of comparing one by one

## Example
- Given: `l = 5, 6, 4, 1, 3, 2`

- Real `minrun` would be `6` here (`n < 64`, so it's just `n`, and the whole list becomes one Insertion Sort). To actually see the merging, let's pretend `minrun = 3`

- Finding runs:
    - Start at index 0: `5, 6` is ascending, `4` breaks it
    - Run is `5, 6`, length `2 < 3`, so extend with Insertion Sort
    - Insert `4`: `l = 4, 5, 6, 1, 3, 2`
    - Run 1 = `4, 5, 6`

    - Start at index 3: `1, 3` is ascending, `2` breaks it
    - Run is `1, 3`, length `2 < 3`, so extend with Insertion Sort
    - Insert `2`: `l = 4, 5, 6, 1, 2, 3`
    - Run 2 = `1, 2, 3`

- Merging:
    - Merge `4, 5, 6` and `1, 2, 3`
    - `4` vs `1` → take `1`
    - `4` vs `2` → take `2`
    - `4` vs `3` → take `3`
    - Right part is empty, append the rest of left
    - `l = 1, 2, 3, 4, 5, 6`

## Runtime Complexity
- Best case: already sorted list, like `l = 1, 2, 3, 4, 5, 6`
    - The whole list is `1` run, found with `n - 1` comparisons, no merging at all
    - $\boxed{\mathcal{O}(n)}$

- Worst case: no natural runs, every run is built by Insertion Sort
    - Number of runs: $\frac{n}{minrun}$
    - Insertion Sort on each run: $minrun^2$, in total $\frac{n}{minrun} \times minrun^2 = n \times minrun$
    - Since `minrun` is at most `64` (a constant), this is just $\mathcal{O}(n)$
    - Merging: $\log_2 \frac{n}{minrun}$ levels, `n` work per level
    - Total: $\boxed{\mathcal{O}(n \log n)}$

## Properties
- Not in-place, Space: $\mathcal{O}(n)$ worst case (a temporary list is needed to merge, but only for the smaller of the two runs)
- Stable
- Adaptive: the more sorted the input, the faster it gets (unlike Merge Sort, which always does the same work)
- Used in the real world: Python's `sort()` / `sorted()`, Java's `Arrays.sort()` for objects


## Simplified Version (in my solutions)
- My code is a **simplified** version: fixed run size, Insertion Sort each run, then merge in pairs
- It does not detect natural runs or gallop
- CPython 3.11+ merges with the *Powersort* policy instead of the stack rules
