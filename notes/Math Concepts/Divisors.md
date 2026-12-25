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
    while i <= floor(N / i):      // same as i*i <= N, without overflow
        if N % i == 0:
            count = count + 1
            if i != N / i:        // don't count the square root twice
                count = count + 1
        i = i + 1
    return count
```
- **Time**: $O(\sqrt{N})$
- **\*** Only **Perfect Squares** have an *odd* number of Divisors

## Compare
| $N$       | Brute Force                | Square Root  |
| --------- | -------------------------- | ------------ |
| $10^6$    | $10^6$ steps               | $10^3$ steps |
| $10^{12}$ | $10^{12}$ steps (too slow) | $10^6$ steps |