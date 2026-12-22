# STL Multimap
- Same as [[STL Map]], but it can store **duplicate keys**
- Header: `<map>` (same header as map)
- Still **sorted by key**, still a balanced binary search tree
- Everything works the same as map, with one exception: **`mpp[key]` cannot be used**

## Why `[]` Doesn't Work
- With duplicate keys, `mpp[2]` is ambiguous: which of the values for key `2` should it return or overwrite?
- So use `insert`, `emplace` and `find` instead

## Operations
```cpp
multimap<int, int> mpp;

mpp.insert({1, 10});                  // {1, 10}
mpp.insert({1, 20});                  // {1, 10}, {1, 20}    same key allowed
mpp.emplace(2, 30);                   // {1, 10}, {1, 20}, {2, 30}

for (auto it : mpp) {
    cout << it.first << " " << it.second << endl;
}
```
- Entries with equal keys stay in **insertion order** among themselves
- `it` is a pair, `.first` is the key and `.second` is the value, as in map

## find, count, erase
```cpp
auto it = mpp.find(1);                // iterator to ONE entry with key 1 (the first)
int cnt = mpp.count(1);               // 2   (number of entries with key 1)

mpp.erase(1);                         // erases ALL entries with key 1
mpp.erase(mpp.find(2));               // erases only ONE entry
```
- `erase(key)` removes **every** entry with that key
- `erase(iterator)` removes just that one entry (same idea as [[STL Multiset]])

## Getting All Values of a Key
```cpp
auto range = mpp.equal_range(1);      // pair of iterators: [first, last)
for (auto it = range.first; it != range.second; it++) {
    cout << it->second << " ";        // 10 20
}
```
- `equal_range(key)` gives the range of all entries with that key
- Same as `lower_bound(key)` to `upper_bound(key)`

## Same as Map
- `lower_bound`, `upper_bound`, `size`, `empty`, `swap`, `clear`, `begin`, `end`, `rbegin`, `rend`

## Things to Remember
- No `[]` operator, that is the only difference you will notice
- `find(key)` returns an iterator to one of the matching entries, or `end()` if absent
- If you want each key to hold several values, a `map<int, vector<int>>` is often a cleaner alternative
- Need unique keys? Use [[STL Map]]

## Complexity
| Operation | Complexity |
|---|---|
| `insert`, `emplace` | $\mathcal{O}(\log n)$ |
| `find` | $\mathcal{O}(\log n)$ |
| `count`, `equal_range` | $\mathcal{O}(\log n + k)$ |
| `erase(key)` | $\mathcal{O}(\log n + k)$ |
| `erase(iterator)` | $\mathcal{O}(1)$ amortized |
| `lower_bound`, `upper_bound` | $\mathcal{O}(\log n)$ |
| `size`, `empty`, `swap` | $\mathcal{O}(1)$ |

(`k` = number of entries with that key)
