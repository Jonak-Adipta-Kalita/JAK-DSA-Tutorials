# STL Set
- Stores **sorted** and **unique** elements
- Header: `<set>`
- Implemented as a **balanced binary search tree** (red-black tree), which is why operations take $\mathcal{O}(\log n)$
- Default order is ascending

## Insert
```cpp
set<int> st;

st.insert(1);             // {1}
st.emplace(2);            // {1, 2}
st.insert(2);             // {1, 2}      duplicate, ignored
st.insert(4);             // {1, 2, 4}
st.insert(3);             // {1, 2, 3, 4}   kept sorted automatically
```
- Duplicates are silently ignored
- You can't choose the position, the set decides it (so no `push_back`)
- The insert functions of vector can be used too (like inserting a range), but that only increases efficiency in some cases

## Same as Vector
- `begin`, `end`, `rbegin`, `rend`, `size`, `empty`, `swap` work the same as in [[STL Vector]]
- Looping gives the elements in **sorted order**
- No `[i]` indexing and no `it + 2` (not random access), use `it++`

## find
```cpp
// st = {1, 2, 3, 4, 5}
auto it = st.find(3);     // iterator pointing to 3
auto it = st.find(6);     // st.end(), because 6 is not present
```
- `find(x)` returns an **iterator** to `x`
- If `x` is not found, it returns `st.end()`
- Check with `if (st.find(x) != st.end())`

## count
```cpp
int cnt = st.count(1);    // 1 if present, 0 if not
```
- For a set the answer is only **0 or 1** (since elements are unique)

## erase
```cpp
// st = {1, 2, 3, 4, 5}
st.erase(5);              // {1, 2, 3, 4}   erases the VALUE 5, takes O(log n)

auto it = st.find(3);
st.erase(it);             // erases the element at the iterator, takes O(1) (amortized)

// st = {1, 2, 3, 4, 5}
auto it1 = st.find(2);
auto it2 = st.find(4);
st.erase(it1, it2);       // {1, 4, 5}   range [first, last)
```
- `erase(value)`: finds it, then removes it, $\mathcal{O}(\log n)$
- `erase(iterator)`: removes directly, $\mathcal{O}(1)$ amortized (no searching needed)
- `erase(first, last)`: removes the range **[first, last)**, `first` included, `last` excluded
    - above: `2` and `3` are removed, `4` stays

## lower_bound and upper_bound
```cpp
auto it = st.lower_bound(2);   // first element >= 2
auto it = st.upper_bound(3);   // first element >  3
```
- Work the same way as in vector
- `lower_bound(x)`: iterator to the first element **not less than** `x` (`>= x`)
- `upper_bound(x)`: iterator to the first element **greater than** `x` (`> x`)
- Both return `st.end()` if no such element exists
- Prefer the member functions `st.lower_bound(x)` over the generic `lower_bound(st.begin(), st.end(), x)`, which is $\mathcal{O}(n)$ on a set

## Things to Remember
- Sorted + Unique, that's the whole idea
- Elements can't be modified in place (changing them could break the ordering), erase and insert instead
- For a **descending** set: `set<int, greater<int>> st;`
- Need duplicates? Use [[STL Multiset]]
- Don't need sorting? [[STL Unordered Set]] is faster on average ($\mathcal{O}(1)$)

## Complexity
| Operation | Complexity |
|---|---|
| `insert`, `emplace` | $\mathcal{O}(\log n)$ |
| `find`, `count` | $\mathcal{O}(\log n)$ |
| `erase(value)` | $\mathcal{O}(\log n)$ |
| `erase(iterator)` | $\mathcal{O}(1)$ amortized |
| `lower_bound`, `upper_bound` | $\mathcal{O}(\log n)$ |
| `begin`, `end`, `size`, `empty`, `swap` | $\mathcal{O}(1)$ |
| traversal | $\mathcal{O}(n)$ |
