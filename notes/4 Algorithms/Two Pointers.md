# Two Pointers
- "*Two indices moving through the data, so one pass is enough*"

## Opposite Ends
```
l = 0, r = n - 1
while l < r:
    work with a[l] and a[r]
    l = l + 1, r = r - 1
```
- Used in: [[Arrays#Reverse]], [[Strings#Reverse]], [[Palindrome Check]]

## One per Sequence
```
i = 0, j = 0
while i < length(x) and j < length(y):
    take the smaller, move that pointer
```
- Used in: the merge step of [[Merge Sort]]

## Boundary and Scanner
- One marks where the "good part" ends, the other scans
- Used in: partition of [[Quick Sort]]

## When to think of it
- Comparing **mirrored** positions, merging **sorted** data, partitioning **in place**
