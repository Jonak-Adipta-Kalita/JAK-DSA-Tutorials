# Hashing
- "***Store** information once, so it can be **fetched** quickly later*"
- **Two Steps**: *Pre-compute* -> then *Fetch*
- Without it, counting $x$ in an array takes $O(n)$ **per query**, so $O(q \cdot n)$ for $q$ queries

## 1. Array Hashing (Numbers)
- The **Value itself is the Index**
```
// values are in [0, MAXV]
freq = array of size MAXV + 1, all 0

for x in arr:                 // Pre-compute
    freq[x] = freq[x] + 1

function count(q):            // Fetch
    if q < 0 or q > MAXV: return 0
    return freq[q]
```
- **Dry Run**: `arr = [1, 3, 2, 1, 3]`

| Index | 0 | 1 | 2 | 3 |
|---|---|---|---|---|
| `freq` | 0 | 2 | 1 | 2 |

- **Time**: $O(n)$ to build, $O(1)$ per query | **Space**: $O(MAXV)$

### The Limit
- Array size depends on the **largest Value**, not on how many elements there are
- Usual safe sizes for an `int` array in C++ (depends on the Memory Limit):
    - Inside `main` -> around $10^5$ to $10^6$
    - Global -> around $10^7$
- `bool` arrays can be bigger

### Negative Numbers
- **Shift** by an *offset*
```
// values are in [lo, hi]
freq = array of size hi - lo + 1, all 0
freq[x - lo] = freq[x - lo] + 1
```

## 2. Array Hashing (Characters)
- A Character is stored as a Number (ASCII), so it can be an Index

| Characters | Size | Index |
|---|---|---|
| Lowercase only | 26 | `c - 'a'` |
| Uppercase only | 26 | `c - 'A'` |
| All (extended ASCII) | 256 | `code(c)` |

```
freq = array of size 26, all 0
for c in s:
    freq[c - 'a'] = freq[c - 'a'] + 1
```
- No limit problem here, coz the size is *fixed and small*
- **\*** In C++, `char` may be *signed*, use `(unsigned char) c` for the 256 case

## 3. Map Hashing
- Stores **(Key, Value)** pairs, *only for Keys which actually appear*
- For **huge**, negative or non-integer Keys (strings, pairs, ...)
```
freq = empty map
for x in arr:
    freq[x] = freq[x] + 1     // missing Key starts at 0

function count(q):
    if q not in freq: return 0
    return freq[q]
```
- **\*** In C++, `freq[q]` *inserts* a missing Key, check with `find` or `count` first

| | **Ordered Map** | **Unordered Map** |
|---|---|---|
| C++ | `std::map` | `std::unordered_map` |
| Built with | Balanced Tree | Hash Table |
| Average Time | $O(\log k)$ | $O(1)$ |
| Worst Time | $O(\log k)$ | $O(k)$ |
| Keys in order? | Yes | No |

- $k$ -> no. of different Keys
- Try `unordered_map` first, switch to `map` if you need order or hit the worst case

## Under the Hood
- **Hash Function** -> turns a Key into an Index
    - **Division Method**: `index = key % tableSize` (for non-negative Keys)
- **Collision** -> two Keys get the *same* Index, e.g. 18 and 28 with size 10
    - **Chaining** -> each slot holds a *list* of entries
    - **Open Addressing** -> look for *another free slot*
- Many Collisions -> operations slow down to $O(k)$

## How to Decide
| Keys | Use |
|---|---|
| Small range of numbers | Array |
| Characters | Array (26 / 256) |
| Large or negative numbers, strings | Unordered Map |
| Need Keys sorted | Ordered Map |


## Frequency Problems
- **Step 1** is always the same: `for x in a: freq[x] = freq[x] + 1`
- **Step 2**: walk over `freq`

### Highest Occurring Element
```
best = none, bestCount = 0
for (key, c) in freq:
    if c > bestCount or (c == bestCount and key < best):
        best = key, bestCount = c
```

### Second Highest Occurring
- Two passes is the easy way to get it right
```
top = largest count in freq
second = largest count that is < top      // none -> return -1
return smallest key whose count == second
```

### Highest + Lowest Frequency
```
return max(freq.values) + min(freq.values)
```

- **\*** Map order is *not* sorted, so always decide what happens on a **tie**
- All are $O(n)$ average
