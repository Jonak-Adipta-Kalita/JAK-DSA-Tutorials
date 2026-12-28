# GCD & LCM
- **GCD** (or HCF) -> "*Largest Number that divides **both***"
- **LCM** -> "*Smallest positive Number that **both** divide*"
- Here $a, b$ are positive Integers
- **Example**: $a=12, b=18$ -> GCD $=6$, LCM $=36$

## GCD: Brute Force
- Try every Number from the smaller one downwards, see [[Divisors]]
```
function gcd(a, b):
    for i = min(a, b) down to 1:
        if a % i == 0 and b % i == 0:
            return i
```
- **Time**: $O(\min(a, b))$

## GCD: Euclidean Algorithm
$$\boxed{\gcd(a, b) = \gcd(b,\; a \bmod b)} \qquad \boxed{\gcd(a, 0) = a}$$

```
function gcd(a, b):
    while b != 0:
        r = a % b
        a = b
        b = r
    return a
```
- **Recursive**:
```
function gcd(a, b):
    if b == 0: return a
    return gcd(b, a % b)
```
- **Dry Run** `gcd(48, 18)`:

| $a$ | $b$ | `a % b` |
|---|---|---|
| 48 | 18 | 12 |
| 18 | 12 | 6 |
| 12 | 6 | 0 |
| 6 | 0 | stop -> **GCD = 6** |

- If $a < b$, the first step just *swaps* them
- **Time**: $O(\log(\min(a, b)))$

- **Variant** (used in my solutions): reduce whichever is *larger*, stop when one becomes 0
```
function gcd(a, b):
    a = abs(a), b = abs(b)
    while a > 0 and b > 0:
        if a > b: a = a % b
        else: b = b % a
    if a == 0: return b
    return a
```

### Why Euclid Works
$$
\begin{gathered}
a = qb + r \qquad \text{where, } q = \left\lfloor \frac{a}{b} \right\rfloor, \; r = a \bmod b \\ \\
\text{If } d \text{ divides } a \text{ and } b, \text{ it divides } r = a - qb \\ \\
\text{If } d \text{ divides } b \text{ and } r, \text{ it divides } a = qb + r \\ \\
\implies \text{Both pairs have the same Common Divisors} \implies \boxed{\gcd(a,b) = \gcd(b,r)}
\end{gathered}
$$

## LCM
$$\boxed{\gcd(a,b) \times \text{lcm}(a,b) = a \times b}$$

```
function lcm(a, b):
    if a == 0 or b == 0: return 0
    return (abs(a) / gcd(a, b)) * abs(b)
```
- **\*** *Divide first*, then multiply -> `a * b` can overflow
- $\text{lcm}(12, 18) = (12 / 6) \times 18 = 36$

## More than Two Numbers
- Combine *one at a time*
```
g = arr[0], l = arr[0]
for i = 1 to length(arr) - 1:
    g = gcd(g, arr[i])
    l = lcm(l, arr[i])
```
- **\*** The product formula does *not* work directly for 3 or more Numbers

## Good to Know
- $\gcd(a, b) = 1$ -> **Co-Prime**, e.g. 8 and 15

- Simplifying a Fraction -> divide top and bottom by the GCD

- "When do two repeating events meet again?" -> LCM

- In C++17 -> `std::gcd` and `std::lcm` from `<numeric>`
