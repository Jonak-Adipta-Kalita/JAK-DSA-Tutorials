# STL Multiset
- Same as [[STL Set]], but it **stores duplicate elements too**
- Header: `<set>` (same header as set)
- Still **sorted**, still a balanced binary search tree
- Everything else works the same as set

## Insert and Erase
```cpp
multiset<int> ms;

ms.insert(1);                         // {1}
ms.insert(1);                         // {1, 1}
ms.insert(1);                         // {1, 1, 1}

ms.erase(1);                          // erases ALL the 1's -> {}
```
- `erase(value)` removes **every** copy of that value

## count
```cpp
int cnt = ms.count(1);                // number of 1's (can be more than 1 now)
```
- Unlike set, the answer isn't limited to 0 or 1
- Complexity is $\mathcal{O}(\log n + k)$, where `k` is the number of matches

## Erasing Only One Copy
```cpp
// ms = {1, 1, 1}
ms.erase(ms.find(1));                 // {1, 1}   only a SINGLE one erased
```
- `find(1)` returns an iterator to **one** occurrence (the first one)
- `erase(iterator)` removes just that element
- This is how you remove a single copy, since `erase(1)` removes all

## Erasing a Range
```cpp
// ms = {1, 1, 1}
ms.erase(ms.find(1), ms.find(1) + 2); // {1}   removes 2 elements
```
- Range is **[first, last)**, `last` excluded
- Note: `ms.find(1) + 2` **won't compile** on a multiset, because its iterators don't support `+` (not random access)
    - the video writes it this way, but a working version is:
```cpp
auto it = ms.find(1);
ms.erase(it, next(it, 2));            // next(it, 2) moves the iterator 2 steps ahead
```

## Same as Set
- `begin`, `end`, `rbegin`, `rend`, `size`, `empty`, `swap`
- `find`, `lower_bound`, `upper_bound`
- Looping gives elements in sorted order, duplicates included

## Things to Remember
- `erase(value)` removes **all** copies, `erase(iterator)` removes **one**
- `find(x)` returns an iterator to the first copy of `x`, or `end()` if absent
- For a descending multiset: `multiset<int, greater<int>> ms;`
- Need unique elements? Use [[STL Set]]

## Complexity
| Operation | Complexity |
|---|---|
| `insert`, `emplace` | $\mathcal{O}(\log n)$ |
| `find` | $\mathcal{O}(\log n)$ |
| `count` | $\mathcal{O}(\log n + k)$ |
| `erase(value)` | $\mathcal{O}(\log n + k)$ |
| `erase(iterator)` | $\mathcal{O}(1)$ amortized |
| `lower_bound`, `upper_bound` | $\mathcal{O}(\log n)$ |
| `size`, `empty`, `swap` | $\mathcal{O}(1)$ |
