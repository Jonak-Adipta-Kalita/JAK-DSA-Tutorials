# Factorial & Fibonacci
## Factorial
$$\boxed{n! = n \times (n-1)!, \qquad 0! = 1}$$
```
function factorial(n):          // n >= 0
    value = 1
    for i = 2 to n:
        value = value * i
    return value
```
```
function factorial(n):
    if n <= 1: return 1
    return n * factorial(n - 1)
```
- **Time**: $O(n)$ | **Space**: $O(1)$ loop, $O(n)$ [[Recursion]]
- **\*** Overflows fast: $12!$ is the last to fit 32-bit, $20!$ the last for 64-bit

## Fibonacci
- *Not solved yet in my problems*
$$\boxed{F(n) = F(n-1) + F(n-2), \qquad F(0)=0,\; F(1)=1}$$
- 0, 1, 1, 2, 3, 5, 8, 13, ...

| Way | Idea | Time | Space |
|---|---|---|---|
| Plain Recursion | two calls each time | $O(2^n)$ | $O(n)$ |
| Memoization | store each $F(k)$ once | $O(n)$ | $O(n)$ |
| Two Variables | keep only the last two | $O(n)$ | $O(1)$ |
