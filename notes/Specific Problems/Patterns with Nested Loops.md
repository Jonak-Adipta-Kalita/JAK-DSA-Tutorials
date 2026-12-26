# Approach
- Number of Lines -> Outer Loop
- Inner Loop -> focus on the columns and linked them to the rows

- Printing will happen inside the Inner Loop
- Observe Symmetry!

# Using Nested-Loops
## Pseudocode
```
for i = 0 -> n {
    for j = 0 -> m {
        body
    }
}
```

- The for-loop: `[a, b)`
    - `a` is inclusive, `b` is exclusive
    - Runs `b - a` times

- Inner loop restarts on every outer iteration
- Body runs `n * m` times
- Triangular: inner loop becomes `j = i + 1 -> n`

## In Python
### Syntax
```python
for i in range(n):
    for j in range(m):
        body(i, j)

# triangular
for i in range(n):
    for j in range(i + 1, n):
        body(i, j)
```

### Differences
- `range(a, b)` is already `[a, b)`
- `_` for an unused variable
- No labeled `break`, so use a flag, a function, or `for-else`

```python
for i in range(n):
    for j in range(m):
        if grid[i][j] == target:
            break
    else:
        continue
    break
```

## In TypeScript
### Syntax
```ts
for (let i = 0; i < n; i++) {
    for (let j = 0; j < m; j++) {
        body(i, j);
    }
}

// triangular
for (let i = 0; i < n; i++) {
    for (let j = i + 1; j < n; j++) {}
}
```

### Differences
- `<` keeps `b` exclusive
- `let`, not `var`
- Labeled `break` / `continue` works
- No print without newline, so build a string per row

```ts
outer: for (let i = 0; i < n; i++) {
    for (let j = 0; j < m; j++) {
        if (grid[i][j] === target) break outer;
    }
}

for (const row of grid) {
    for (const cell of row) {
    }
}
```

## In Go
### Syntax
```go
for i := 0; i < n; i++ {
    for j := 0; j < m; j++ {
        body(i, j)
    }
}

// triangular
for i := 0; i < n; i++ {
    for j := i + 1; j < n; j++ { }
}
```

### Differences
- Only one loop keyword: `for`
- Don't reuse `i` in the inner loop, it shadows the outer one
- Unused variables are compile errors, use `_`
- Labeled `break` / `continue` works

```go
outer:
for i := 0; i < n; i++ {
    for j := 0; j < m; j++ {
        if grid[i][j] == target {
            break outer
        }
    }
}

for range n { }                  // Go 1.22+, repeat n times
for _, row := range grid {
    for _, v := range row { }
}
```

## In C++
### Syntax
```cpp
for (int i = 0; i < n; ++i) {
    for (int j = 0; j < m; ++j) {
        body(i, j);
    }
}

// triangular
for (int i = 0; i < n; ++i)
    for (int j = i + 1; j < n; ++j) { }
```

### Differences
- No labeled `break`, so use a function with `return`, a flag, or `goto`
- `size_t` is unsigned, `i - 1` at `0` wraps around
- `'\n'` is faster than `endl` (`endl` flushes)

```cpp
for (int i = 0; i < n; ++i) {
    for (int j = 0; j < m; ++j) {
        if (grid[i][j] == target) goto done;
    }
}
done:;

for (auto& row : grid)
    for (auto& cell : row) { }
```

## In Java
### Syntax
```java
for (int i = 0; i < n; i++) {
    for (int j = 0; j < m; j++) {
        body(i, j);
    }
}

// triangular
for (int i = 0; i < n; i++)
    for (int j = i + 1; j < n; j++) { }
```

### Differences
- Labeled `break` / `continue` works
- Enhanced for has no index
- `IntStream.range(a, b)` is `[a, b)`
- Variables used in a lambda must be effectively final

```java
outer:
for (int i = 0; i < n; i++) {
    for (int j = 0; j < m; j++) {
        if (grid[i][j] == target) break outer;
    }
}

for (int[] row : grid)
    for (int v : row) { }
```

## Comparison

|            | Header for `[a, b)`           | Labeled break | Built-in range        |
| ---------- | ----------------------------- | ------------- | --------------------- |
| Python     | `range(a, b)`                 | no            | yes                   |
| TypeScript | `for (let i = a; i < b; i++)` | yes           | no                    |
| Go         | `for i := a; i < b; i++`      | yes           | `range n` (from 0)    |
| C++        | `for (int i = a; i < b; ++i)` | no            | `views::iota` (C++20) |
| Java       | `for (int i = a; i < b; i++)` | yes           | `IntStream.range`     |

## Complexity
- Two nested loops over `n` -> $\mathcal{O}(n^2)$
- Total work = outer count $\times$ inner count
