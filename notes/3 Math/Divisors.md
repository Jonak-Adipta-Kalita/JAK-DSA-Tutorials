# Divisors
- "*$d$ is a Divisor of $N$ if $N \bmod d = 0$*"
- Here $N \geq 1$

## Brute Force
```
function countDivisors(N):
    count = 0
    for i = 1 to N:
        if N % i == 0:
            count = count + 1
    return count
```
- **Time**: $O(N)$

## Square Root Method
- Divisors come in **Pairs** $(i, \frac{N}{i})$
    - $N=36$ -> (1,36), (2,18), (3,12), (4,9), (6,6)
- **Why** $\sqrt{N}$ is enough:
$$
\begin{gathered}
\text{Let } i \cdot j = N \text{ and } i \leq j \\ \\
\implies i^2 \leq i \cdot j = N \implies \boxed{i \leq \sqrt{N}}
\end{gathered}
$$

```
function countDivisors(N):
    count = 0
    i = 1
    while i <= floor(N / i):      // i <= sqrt(N)
        if N % i == 0:
            count = count + 1
            if i != N / i:        // don't count the square root twice
                count = count + 1
        i = i + 1
    return count
```
- **Time**: $O(\sqrt{N})$
- **\*** Only **Perfect Squares** have an *odd* number of Divisors

## The Loop Condition
- `i <= floor(N / i)` means **"keep going while** $i \leq \sqrt{N}$**"**
$$
\begin{gathered}
i \leq \sqrt{N} \iff i \cdot i \leq N \iff i \leq \frac{N}{i} \\ \\
\text{Since } i \text{ is a whole number:} \quad \boxed{i \leq \left\lfloor \frac{N}{i} \right\rfloor}
\end{gathered}
$$
- **Dry Run** ($N=36$):

| $i$ | `floor(N/i)` | Continue? |
|---|---|---|
| 1 | 36 | Yes |
| 5 | 7 | Yes |
| 6 | 6 | Yes ($\sqrt{36}$) |
| 7 | 5 | **No** |

- **Why not** `i * i <= N`? Same meaning, but `i * i` can *overflow* near the limit of the type, `N / i` can't
- In C++, `N / i` on positive integers *already* rounds down

## Listing in Sorted Order
```
function divisors(N):
    small = [], large = []
    i = 1
    while i <= floor(N / i):      // i <= sqrt(N)
        if N % i == 0:
            small.append(i)
            if i != N / i:
                large.append(N / i)
        i = i + 1
    return small + reverse(large)
```

## Perfect Number
- *Sum of divisors **excluding itself** equals N* -> $6 = 1+2+3$, $28 = 1+2+4+7+14$
```
function isPerfect(N):
    if N < 2: return false
    total = 1
    i = 2
    while i <= floor(N / i):
        if N % i == 0:
            total = total + i
            if i != N / i: total = total + N / i
        i = i + 1
    return total == N
```

## Compare
| $N$       | Brute Force                | Square Root  |
| --------- | -------------------------- | ------------ |
| $10^6$    | $10^6$ steps               | $10^3$ steps |
| $10^{12}$ | $10^{12}$ steps (too slow) | $10^6$ steps |


## Related
- [[Prime Number Check]]
- [[GCD & LCM]]
