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

## Complexity
- Two nested loops over `n` -> $\mathcal{O}(n^2)$
- Total work = outer count $\times$ inner count

## Language Syntax
- See [[Loops Across Languages]]

## Related
- [[Pattern Catalogue]]
