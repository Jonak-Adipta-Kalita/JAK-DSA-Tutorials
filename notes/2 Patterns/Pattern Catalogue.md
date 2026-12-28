# Pattern Catalogue
- All 22 patterns as formulas. Approach: [[Patterns with Nested Loops]]
- $i$ = row, from $0$ to $n-1$

## Triangles
| # | Pattern | Row $i$ prints |
|---|---|---|
| 1 | Square | $n$ stars |
| 2 | Right Triangle | $i+1$ stars |
| 3 | Number Triangle | $1 \ldots i+1$ |
| 4 | Repeated Number | $i+1$, written $i+1$ times |
| 5 | Inverted Triangle | $n-i$ stars |
| 6 | Inverted Number | $1 \ldots n-i$ |
| 13 | Floyd's | next $i+1$ values of a counter that never resets |

## Pyramids & Diamonds
| # | Pattern | Row $i$ prints |
|---|---|---|
| 7 | Pyramid | $n-i-1$ spaces, $2i+1$ stars |
| 8 | Inverted Pyramid | $i$ spaces, $2(n-i)-1$ stars |
| 9 | Diamond | Pattern 7, then 8 |
| 10 | Half Diamond | Pattern 2, then 5 (middle row appears twice) |

## Mirrored (left + gap + right)
| # | Pattern | Side | Gap |
|---|---|---|---|
| 12 | Number Crown | $1 \ldots i+1$, then reversed | $2(n-i-1)$ |
| 19 | Cutout, top half | $n-i$ stars | $2i$ |
| 19 | Cutout, bottom half | $i+1$ stars | $2(n-i-1)$ |
| 20 | Butterfly | 19's bottom half, then top half *from* $i=1$ | |

## Alphabets
| # | Pattern | Row $i$ prints |
|---|---|---|
| 14 | Alphabet Triangle | A to `'A' + i` |
| 15 | Inverted | A to `'A' + n-i-1` |
| 16 | Repeated | `'A' + i`, $i+1$ times |
| 17 | Alphabet Pyramid | $n-i-1$ spaces, A up to `'A' + i` and back to A |
| 18 | Reverse Triangle | `'A' + n-1-i` to `'A' + n-1` |

## Condition Based
- **11. Binary Triangle** -> print `(i + j + 1) % 2`
- **21. Hollow Square** -> star if `i == 0 or i == n-1 or j == 0 or j == n-1`, else space
- **22. Concentric Numbers** -> size $2n-1$, print $n - \min(i,\; j,\; size-1-i,\; size-1-j)$
    - The $\min$ is the *distance to the nearest edge*
