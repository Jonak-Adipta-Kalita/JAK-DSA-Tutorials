# Space Complexity
- Efficiency measured as **memory usage** as a function of input size `n`
- Every primitive variable / memory cell takes **1 unit of space**

## Input vs Auxiliary Space
- **Total Space** = Input Space + Auxiliary Space
    - **Input Space**: memory taken by the input itself (can't be avoided)
    - **Auxiliary Space**: the *extra* memory the algorithm uses
    - "Space complexity" usually means the **auxiliary space**
- **In-place Algorithm**: $\mathcal{O}(1)$ auxiliary space (modifies the input directly)

## What Counts as Space?
- Variables and constants declared
- Data structures created (arrays, hash maps, trees, etc.)
- **Recursion Call Stack**
    - each recursive call adds a stack frame
    - Space = (max recursion depth) $\times$ (space per frame)
- Output space (sometimes counted, depends on convention)

## Common Space Complexities
| Complexity | Examples |
|---|---|
| $\mathcal{O}(1)$ | iterative sum, swapping two elements, in-place reversal |
| $\mathcal{O}(\log n)$ | recursive binary search, quicksort call stack (average) |
| $\mathcal{O}(n)$ | copying an array, hash set of elements, merge sort's auxiliary array, recursion of depth n |
| $\mathcal{O}(n \log n)$ | rare, some divide and conquer storing levels of data |
| $\mathcal{O}(n^2)$ | adjacency matrix, 2D DP table |
| $\mathcal{O}(2^n)$ | storing all subsets of a set |

## How to Calculate
1. Count the **extra variables / structures** and their size in terms of `n`
2. For **recursion**: max depth $\times$ space per frame
    - depth = longest chain of *active* calls, not the total number of calls
3. Examples
    - iterative sum: $\mathcal{O}(1)$
    - recursive sum of n: depth $n$ => $\mathcal{O}(n)$
    - recursive binary search: depth $\log n$ => $\mathcal{O}(\log n)$
    - naive Fibonacci: depth $n$ => $\mathcal{O}(n)$ (even though time is $\mathcal{O}(2^n)$)
    - `n x n` DP table => $\mathcal{O}(n^2)$

## Things to Remember
- **Space $\leq$ Time** (always)
    - can't touch more memory cells than there are time steps
    - so $\mathcal{O}(\text{space}) \subseteq \mathcal{O}(\text{time})$
- **Time and space can differ a lot**
    - Naive Fibonacci: Time $\mathcal{O}(2^n)$, Space $\mathcal{O}(n)$
    - Merge Sort: Time $\mathcal{O}(n \log n)$, Space $\mathcal{O}(n)$
    - Heap Sort: Time $\mathcal{O}(n \log n)$, Space $\mathcal{O}(1)$
- **Space can be reused, time cannot**
- **Time-Space Tradeoff**
    - Memoization / Hash Tables / Precomputed tables: more space, less time
    - Recomputing values: less space, more time
- **Hidden space trap**: recursion looks variable-free, but the call stack is real memory (deep recursion => stack overflow)
