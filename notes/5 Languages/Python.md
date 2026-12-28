# Python
- How to do the common things. Loops: [[Loops Across Languages]]

## Input
```python
n = int(input())
a = list(map(int, input().split()))
```

## Math
```python
q, r = 17 // 5, 17 % 5      # 3, 2
p = abs(-13)
x = -13 % 10                # 7
```
- `//` rounds *down*, ints never overflow
- Recursion limit is about 1000 by default

## Strings and Characters
```python
s = "hello"
part = s[1:4]               # [start, end)
rev = s[::-1]
d = int("7")
nxt = chr(ord("A") + 2)
ok, low = s[0].isalnum(), s.lower()
joined = "".join(["a", "b"])
```
- Strings are immutable, use `list(s)` to edit

## Arrays
```python
v = [3, 1, 2]
v.append(4)
v[0], v[1] = v[1], v[0]
v.reverse()
hi, total = max(v), sum(v)
```

## Hash Map
```python
from collections import Counter
freq = {}
for x in v:
    freq[x] = freq.get(x, 0) + 1
counts = Counter(v)
for key, c in freq.items():
    print(key, c)
```

## Sorting
```python
v.sort()
v.sort(reverse=True)
w = sorted(v, key=lambda x: (x % 10, x))
```
- Stable
