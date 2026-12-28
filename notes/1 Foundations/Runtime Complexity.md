# Runtime (Time) Complexity
- Efficiency measured as **number of steps** as a function of input size `n`
- **Primitive operations** (1 unit of time): arithmetic, comparison, assignment, array access by index, return

## Common Runtime Complexities
| Complexity | Name | Example |
|---|---|---|
| $\mathcal{O}(1)$ | Constant | array index access, hash lookup (average) |
| $\mathcal{O}(\log\log n)$ | Log-Logarithmic | interpolation search (uniform data) |
| $\mathcal{O}(\log n)$ | Logarithmic | binary search |
| $\mathcal{O}(\sqrt{n})$ | Square Root | trial division primality test |
| $\mathcal{O}(n)$ | Linear | linear search, single pass |
| $\mathcal{O}(n \log n)$ | Linearithmic | merge sort, heap sort |
| $\mathcal{O}(n^2)$ | Quadratic | bubble / insertion / selection sort |
| $\mathcal{O}(n^3)$ | Cubic | naive matrix multiplication |
| $\mathcal{O}(2^n)$ | Exponential | naive Fibonacci, all subsets |
| $\mathcal{O}(n!)$ | Factorial | all permutations, brute-force TSP |

## How to Calculate (Iterative Code)
1. **Simple statement**: $\mathcal{O}(1)$
2. **Sequence of statements**: **add**, keep the largest
3. **Loop**: (iterations) $\times$ (cost per iteration)
4. **Nested loops**: **multiply** (if independent)
5. **if / else**: **max** of the branches (worst case) + cost of the condition
6. **Function call**: substitute the cost of the function body

### Common Loop Patterns
| Code pattern | Iterations | Complexity |
|---|---|---|
| `for i in 1..n` | $n$ | $\mathcal{O}(n)$ |
| `for i in 1..n: for j in 1..n` | $n^2$ | $\mathcal{O}(n^2)$ |
| `for i in 1..n: for j in 1..i` | $\frac{n(n+1)}{2}$ | $\mathcal{O}(n^2)$ |
| `i = 1; while i < n: i *= 2` | $\log_2 n$ | $\mathcal{O}(\log n)$ |
| `i = n; while i > 1: i /= 2` | $\log_2 n$ | $\mathcal{O}(\log n)$ |
| `for i in 1..n: j = 1; while j < n: j *= 2` | $n \log n$ | $\mathcal{O}(n \log n)$ |
| `for i = 1; i*i <= n; i++` | $\sqrt{n}$ | $\mathcal{O}(\sqrt{n})$ |
| two loops one after another | $n + n$ | $\mathcal{O}(n)$ |
| loops over different inputs `n`, `m` | $n \cdot m$ | $\mathcal{O}(nm)$ (don't merge variables) |

## How to Calculate (Recursive Code)
1. Write the **recurrence** $T(n)$ = (work at this call) + (time of recursive calls), base case $T(1) = \mathcal{O}(1)$
2. **Solve** it with:
    - **Substitution / Unrolling**: expand repeatedly, spot the pattern, sum it
    - **Recursion Tree**: (work per level) $\times$ (number of levels)
    - **Master Theorem** (below)

### Common Recurrences
| Recurrence | Solution | Example |
|---|---|---|
| $T(n) = T(n-1) + \mathcal{O}(1)$ | $\mathcal{O}(n)$ | factorial, linear recursion |
| $T(n) = T(n-1) + \mathcal{O}(n)$ | $\mathcal{O}(n^2)$ | recursive selection sort |
| $T(n) = T(n/2) + \mathcal{O}(1)$ | $\mathcal{O}(\log n)$ | binary search |
| $T(n) = T(n/2) + \mathcal{O}(n)$ | $\mathcal{O}(n)$ | quickselect (average) |
| $T(n) = 2T(n/2) + \mathcal{O}(1)$ | $\mathcal{O}(n)$ | tree traversal |
| $T(n) = 2T(n/2) + \mathcal{O}(n)$ | $\mathcal{O}(n \log n)$ | merge sort |
| $T(n) = 2T(n-1) + \mathcal{O}(1)$ | $\mathcal{O}(2^n)$ | Tower of Hanoi |
| $T(n) = T(n-1) + T(n-2) + \mathcal{O}(1)$ | $\mathcal{O}(1.618^n)$ | naive Fibonacci |

### Master Theorem
- For $T(n) = a\,T\!\left(\frac{n}{b}\right) + f(n)$, with $a \geq 1,\ b > 1$
    - $a$ = number of subproblems, $b$ = shrink factor, $f(n)$ = split/combine work
- Compare $f(n)$ with $n^{\log_b a}$ (work at the leaves):
    - **Case 1**: $f(n) = \mathcal{O}(n^{c})$, $c < \log_b a$ => $\Theta(n^{\log_b a})$ *(leaves dominate)*
    - **Case 2**: $f(n) = \Theta(n^{\log_b a})$ => $\Theta(n^{\log_b a} \log n)$ *(every level equal)*
    - **Case 3**: $f(n) = \Omega(n^{c})$, $c > \log_b a$ (plus regularity condition) => $\Theta(f(n))$ *(root dominates)*
- Example: merge sort, $a=2, b=2, f(n)=n$ => Case 2 => $\Theta(n \log n)$
- Doesn't apply to $T(n-1)$ style or unequal splits: use unrolling

## Amortized Analysis
- Average cost per operation over a **worst-case sequence** (no probability involved)
- e.g. dynamic array `append`: occasional $\mathcal{O}(n)$ resize, but $\mathcal{O}(1)$ amortized (doubling => total $\leq 2n$ for $n$ appends)
- Differs from average case: amortized is a **guarantee**
