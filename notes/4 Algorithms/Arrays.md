# Arrays
- Contiguous elements, index $0$ to $n-1$ | access $O(1)$, scanning $O(n)$

## One Pass (keep a running answer)
```
result = start
for x in a:
    update result with x
```
| Problem | Start | Update |
|---|---|---|
| Sum | 0 | `result + x` |
| Count Odd | 0 | `+1` if `x % 2 != 0` |

## Check Sorted
- Compare each **neighbour** pair, one bad pair is enough
```
for i = 0 to n - 2:
    if a[i] > a[i + 1]: return false
return true
```

## Reverse
- **New Array** -> append from the back, $O(n)$ space
- **In Place** -> [[Two Pointers]], $O(1)$ space
```
l = 0, r = n - 1
while l < r:
    swap a[l], a[r]
    l = l + 1, r = r - 1
```

## Recursively
```
function sum(a, i):              // start with i = n - 1
    if i < 0: return 0
    return a[i] + sum(a, i - 1)

function reverse(a, l, r):
    if l >= r: return
    swap a[l], a[r]
    reverse(a, l + 1, r - 1)
```
- Both use $O(n)$ stack (reverse goes $n/2$ deep), see [[Recursion]]
