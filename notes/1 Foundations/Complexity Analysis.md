# Complexity Analysis Basics
## Computational Model
- 1) Single CPU, no multi processing
- 2) Everything is available in RAM
- 3) Every access takes the same time
- So, we only look at the efficiency of the logic, without the hardware interfering
- **Primitive Operation**: anything that takes **1 unit** (of time or of space)

## Study of Cases
- **Best Case**: the fewest steps / least memory over all inputs of size n
- **Worst Case**: the most steps / most memory over all inputs of size n (generally referred)
- **Average Case**: the expected value, given an assumption about how likely each input is
- e.g. Linear Search: best $\mathcal{O}(1)$ (first element), worst $\mathcal{O}(n)$ (last / not found)

## Asymptotic Growth Analysis
- Analyzes how the cost (time or space) grows as the input size `n` gets large
- Ignores constants and lower order terms
    - because the biggest term eventually dominates, and constants depend on hardware

## The Notations
- For functions $f(n), g(n)$, there exist constants $c > 0$ and $n_0$ such that for all $n \geq n_0$:

| Notation | Meaning | Condition |
|---|---|---|
| $f(n) = \mathcal{O}(g(n))$ | grows **no faster** than g (upper bound) | $f(n) \leq c \cdot g(n)$ |
| $f(n) = \Omega(g(n))$ | grows **at least as fast** as g (lower bound) | $f(n) \geq c \cdot g(n)$ |
| $f(n) = \Theta(g(n))$ | grows **as fast** as g (tight bound) | $c_1 g(n) \leq f(n) \leq c_2 g(n)$ |
| $f(n) = o(g(n))$ | grows **strictly slower** than g | $f(n) < c \cdot g(n)$ for every $c$ |
| $f(n) = \omega(g(n))$ | grows **strictly faster** than g | $f(n) > c \cdot g(n)$ for every $c$ |

- $\Theta$ means both $\mathcal{O}$ and $\Omega$ hold
- Big-O is only an upper bound, so $n = \mathcal{O}(n^2)$ is true but loose
    - people usually *mean* the tight bound ($\Theta$) when they say Big-O
- **Case $\neq$ Notation**
    - Best / Worst / Average = *which input* we analyze
    - $\mathcal{O}$ / $\Omega$ / $\Theta$ = *what kind of bound* we put on the result
    - you can say "worst case is $\Theta(n)$" or "best case is $\mathcal{O}(1)$"

## Limit Method (quick check)
- Compute $L = \lim_{n \to \infty} \frac{f(n)}{g(n)}$
    - $L = 0$ => $f = o(g)$ (so also $\mathcal{O}(g)$)
    - $0 < L < \infty$ => $f = \Theta(g)$
    - $L = \infty$ => $f = \omega(g)$ (so also $\Omega(g)$)

## Rules of Simplification
- **Drop constants**: $\mathcal{O}(5n) = \mathcal{O}(n)$
- **Drop lower order terms**: $\mathcal{O}(n^2 + n + 100) = \mathcal{O}(n^2)$
- **Sum rule**: $\mathcal{O}(f) + \mathcal{O}(g) = \mathcal{O}(\max(f, g))$
- **Product rule**: $\mathcal{O}(f) \cdot \mathcal{O}(g) = \mathcal{O}(f \cdot g)$
- **Log bases don't matter**: $\log_2 n = \Theta(\log_{10} n)$ (differ by a constant)
- **Exponent bases do matter**: $2^{n+1} = \Theta(2^n)$ but $2^{2n} \neq \Theta(2^n)$
- **Transitivity**: $f = \mathcal{O}(g)$ and $g = \mathcal{O}(h)$ => $f = \mathcal{O}(h)$

## Growth Order (shared ladder)
- $1 < \log\log n < \log n < \sqrt{n} < n < n\log n < n^2 < n^3 < 2^n < n! < n^n$
- **Polynomial** (efficient): everything up to $n^k$ (including quadratic and cubic)
- **Super-Polynomial** (impractical for large n): $a^n$, $n!$, $n^n$
- Polynomial beats exponential in efficiency (unless you want hardness, as in Cryptography or Encryption)

## Useful Sums
- $1 + 2 + \dots + n = \frac{n(n+1)}{2} = \Theta(n^2)$
- $1 + 2 + 4 + \dots + 2^k = 2^{k+1} - 1 = \Theta(2^k)$
- $1 + \frac{1}{2} + \frac{1}{4} + \dots < 2 = \Theta(1)$
- $1 + \frac{1}{2} + \dots + \frac{1}{n} = \Theta(\log n)$

## Quick Workflow
1. Identify the input size `n` (or `n`, `m` if several)
2. Count the dominant operation (time) or the extra memory (space)
3. Write it as a sum or recurrence
4. Simplify: drop constants and lower order terms
5. State the **case** and the **bound**

## Related
- [[Runtime Complexity]]
- [[Space Complexity]]
