# Prime Numbers
- "*A Prime has **exactly 2** factors: 1 and itself*"
    - 7 -> 1, 7 -> **Prime**
    - 12 -> 1, 2, 3, 4, 6, 12 -> **Composite**
    - 1 -> only 1 factor -> *Neither*

## By Counting Factors
```
function isPrime(N):
    return countDivisors(N) == 2
```
- Uses `countDivisors` from [[Divisors#Square Root Method]], $O(\sqrt{N})$

## Stop Early
- 1 and $N$ are *always* factors (for $N > 1$), so finding **any other** one means *not Prime*
- Only need to look from 2 to $\sqrt{N}$, see [[Divisors#The Loop Condition]]
```
function isPrime(N):
    if N < 2: return false
    i = 2
    while i <= floor(N / i):      // i <= sqrt(N)
        if N % i == 0: return false
        i = i + 1
    return true
```
- **Dry Run**:
    - $N=29$ -> try 2, 3, 4, 5 -> none divide -> **Prime**
    - $N=35$ -> 2, 3, 4 don't, 5 does -> **Not Prime**, stop
- **Time**: $O(\sqrt{N})$ worst case, but *quits early* for Composites

## Count Primes till N
- "*How many Primes lie in $[1, N]$?*"
- **Example**: $N=10$ -> 2, 3, 5, 7 -> **4**
- Source: [takeUforward](https://takeuforward.org/blogs/data-structure-and-algorithm/maths-and-number-theory/count-of-prime-numbers-till-n)

### Brute Force
- Count the factors of *every* Number by trying $1$ to itself
```
count = 0
for num = 2 to N:
    factors = 0
    for d = 1 to num:
        if num % d == 0: factors = factors + 1
    if factors == 2: count = count + 1
return count
```
- **Time**: $O(N^2)$ | **Space**: $O(1)$

### Better: Square Root
- Same outer loop, but check each Number using [[#By Counting Factors]] or [[#Stop Early]]
```
count = 0
for num = 2 to N:
    if isPrime(num): count = count + 1
return count
```
- **Time**: $O(N\sqrt{N})$ | **Space**: $O(1)$

### Optimal: Sieve of Eratosthenes
- **Idea**: Instead of testing each Number, take every Prime and **cross out its multiples**. Whatever survives is Prime
```
function countPrimes(N):
    if N < 2: return 0
    isPrime = array of size N+1, all true
    isPrime[0] = false, isPrime[1] = false

    p = 2
    while p <= floor(N / p):         // p <= sqrt(N)
        if isPrime[p]:
            m = p * p
            while m <= N:
                isPrime[m] = false
                m = m + p
        p = p + 1

    return number of true values in isPrime
```
- **Dry Run** ($N=30$):

| $p$ | Newly crossed out |
|---|---|
| 2 | 4, 6, 8, ..., 30 |
| 3 | 9, 15, 21, 27 |
| 4 | skip (already crossed) |
| 5 | 25 |
| 6 | stop, coz `6 > floor(30/6) = 5` |

- Left: 2, 3, 5, 7, 11, 13, 17, 19, 23, 29 -> **10 Primes**

- **Why start at** $p^2$? Smaller multiples $p \times k$ ($k < p$) were already crossed by a Prime factor of $k$
- **Why stop at** $\sqrt{N}$? Every Composite $\leq N$ has a Prime factor $\leq \sqrt{N}$
- **Time**: $O(N \log \log N)$ | **Space**: $O(N)$

### Compare
| Method      | Time               | Space  |
| ----------- | ------------------ | ------ |
| Brute Force | $O(N^2)$           | $O(1)$ |
| Square Root | $O(N\sqrt{N})$     | $O(1)$ |
| Sieve       | $O(N \log \log N)$ | $O(N)$ |


## Related
- [[Divisors]]
- [[Recursion]] (recursive prime check)
