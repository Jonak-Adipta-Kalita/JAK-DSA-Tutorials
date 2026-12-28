# Digits and Bases
- "*Pulling a Number apart, **one digit at a time**, in any Base*"
- **Notation**:
    - $n$ -> Number ($n \geq 0$ here)
    - $b$ -> Base (10, 2, 8, 16, ...)

## The Two Operations
- `n % b` -> gives the **Last Digit**
- `floor(n / b)` -> **Removes** the Last Digit
$$\boxed{n = b \cdot \left\lfloor \frac{n}{b} \right\rfloor + (n \bmod b)}$$

| $n$ | $b$ | `n % b` | `floor(n/b)` |
|---|---|---|---|
| 1234 | 10 | 4 | 123 |
| 13 (1101 in binary) | 2 | 1 | 6 (110) |
| 83 (123 in octal) | 8 | 3 | 10 (12) |

## Extracting all Digits
```
function digits(n, b):
    if n == 0: return [0]
    result = []
    while n > 0:
        result.append(n % b)
        n = floor(n / b)
    reverse(result)          // digits come out last-first
    return result
```
- **Time**: $O(\log_b n)$

## Counting Digits
- **Loop**:
```
function countDigits(n, b):
    count = 0
    do:
        count = count + 1
        n = floor(n / b)
    while n > 0
    return count
```

- **Logarithm** ($n \geq 1$):
$$\boxed{\text{digits} = \lfloor \log_b n \rfloor + 1}$$

- **Derivation**:
$$
\begin{gathered}
\text{A number with } d \text{ digits lies in:} \quad b^{d-1} \leq n < b^{d} \\ \\
\text{Taking } \log_b: \quad d-1 \leq \log_b n < d \\ \\
\implies \boxed{d = \lfloor \log_b n \rfloor + 1}
\end{gathered}
$$

- Any base: $\log_b n = \frac{\log n}{\log b}$
- **\*** $n = 0$ -> handle separately, $\log 0$ is undefined
- **\*** Floating Point can be *off by one* near powers of $b$
    - `log(1000) / log(10)` gives `2.9999999999999996` -> 3 digits instead of 4
    - For exact answers, use the **Loop**

## Base `b` back to Decimal
```
function toDecimal(digitList, b):      // most significant first
    value = 0
    for d in digitList:
        value = value * b + d
    return value
```

## Watch Out
- **Base 2**: `n % 2` is same as `n AND 1`, `floor(n/2)` is same as `n >> 1`
- **Negative Numbers**: Languages differ
    - C++ -> `-13 % 10 = -3`, `-13 / 10 = -1` (rounds *towards 0*)
    - Python -> `-13 % 10 = 7`, `-13 // 10 = -2` (rounds *down*)


## Digit Problems
- **One Template** for all of them
```
n = abs(n)
while n > 0:
    d = n % 10
    use(d)
    n = floor(n / 10)
```

| Problem | Start | `use(d)` |
|---|---|---|
| Count Digits | `count = 0` | `count + 1` (**\*** `n == 0` -> 1) |
| Count Odd Digits | `count = 0` | `if d % 2 != 0: count + 1` |
| Largest Digit | `best = 0` | `best = max(best, d)` |
| Sum of Digits | `sum = 0` | `sum + d` |
| Reverse Number | `rev = 0` | `rev = rev * 10 + d`, restore the sign at the end |
| Palindrome Number | `rev = 0` | reverse, compare with original (negative -> false), see [[Palindrome Check]] |
| Armstrong | `total = 0` | `total + d^k`, where $k$ = digit count |

- **Armstrong**: $153 = 1^3 + 5^3 + 3^3$
    - Count $k$ *before* the loop, and keep a copy of $n$ to compare
