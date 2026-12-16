- Efficiency is considered in terms of Runtime Complexity

- Computational Modal
    - 1) Single CPU, no multi processing
    - 2) Everything is available in RAM
    - 3) Every access takes same time

- So, only looking at the efficiency at the logic, without the hardware having any interference

- **Primitive Operations**: all operations that take **1 unit of Time**

- Study of Cases
    - **Best Case**: The fewest steps over all inputs of size n
    - **Worst Case**: The most steps over all inputs of size n (generally referred)

    - **Average Case**: The expected number of steps, given an assumption about how likely each input is

## Asymptotic Growth Analysis
- Analyzes how an Algorithm's running time grows as the input size `n` gets large

- It ignores constants and lower order terms
    - because, due to hardware, the biggest term eventually dominates

- The Notations: (for $n \gg n_{\circ}$)
    - $f = \mathcal{O}(n)$ means, grows no faster than g => $f(n) \leq c\cdot g(n)$
    - $f = \Omega(n)$ means, grows at least as fast as g => $f(n) \geq c\cdot g(n)$
    - $f = \Uptheta(n)$ means, grows as fast as g => $c_{1}\cdot g(n) \leq f(n) \leq c_{2}\cdot g(n)$

- (people, when they refer to the Big-O notation, they usually refer to the Big-Theta notation, in the *worst* case ;-;)

## The Common Runtime Complexities
- Grows faster with `n` increase in size, in increasing order below

- Polynomial Time (P):
    - **Constant**: $\mathcal{O}(n)$
    - **Log-Logarithmic**: $\mathcal{O}(\log \log n)$
    - **Logarithmic**: $\mathcal{O}(\log n)$
    - **Square Root**: $\mathcal{O}(\sqrt{ n})$
    - **Linear**: $\mathcal{O}(n)$
    - **Linearithmic**: $\mathcal{O}(n \log n)$
- Exponential Time:
    - **Quadratic**: $\mathcal{O}(n^2)$
    - **Cubic**: $\mathcal{O}(n^3)$
    - **Exponential**: $\mathcal{O}(a^n)$
    - **Factorial**: $\mathcal{O}(n!)$
    - $\mathcal{O}(n^n)$

- Look at the Graphs for a better idea

- Polynomial Time Algorithms are much better than Exponential Time in terms of efficiency (unless you want them used in Cryptography or Encryption)