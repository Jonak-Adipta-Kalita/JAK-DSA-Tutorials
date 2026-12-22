# STL Map
- Stores data as **key → value** pairs
- Header: `<map>`
- Keys are **unique** and kept **sorted** (ascending by key)
- Implemented as a **balanced binary search tree** (red-black tree), so operations take $\mathcal{O}(\log n)$
- Each entry is stored as a [[STL Pair]]: `.first` is the key, `.second` is the value

## Declaration
```cpp
map<int, int> mpp;                    // int key  -> int value
map<int, pair<int, int>> mpp;         // int key  -> pair value
map<pair<int, int>, int> mpp;         // pair key -> int value
```
- Any type can be the key or value, as long as the key can be **compared** with `<`
- `pair` works as a key out of the box (compared by `first`, then `second`)
- (the snippets reuse the name `mpp` to show alternatives)

## Inserting
```cpp
mpp[1] = 2;                           // {1, 2}
mpp.emplace({3, 1});                  // {3, 1}
mpp.insert({2, 4});                   // {2, 4}
mpp[{2, 3}] = 10;                     // for a map with a pair key
```
- `mpp[key] = value`: creates the key if absent, **overwrites** the value if present
- `insert({k, v})` / `emplace(k, v)`: add only if the key is **not** already present, otherwise ignored
- `emplace({3, 1})` is written with braces in the video, but the more usual form is `emplace(3, 1)`

After the first three inserts on `map<int,int>`, the map is (sorted by key):
```
{1, 2}
{2, 4}
{3, 1}
```

## Traversing
```cpp
for (auto it : mpp) {
    cout << it.first << " " << it.second << endl;
}
```
- Output, in sorted key order:
```
1 2
2 4
3 1
```
- `it` is a **pair**, so use `.first` (key) and `.second` (value)
- Use `auto& it` to avoid copying each pair, `const auto&` if read-only
- With an explicit iterator you write `it->first` or `(*it).first`

## Accessing
```cpp
cout << mpp[1];                       // 2
cout << mpp[5];                       // 0  (key 5 doesn't exist)
```
- `mpp[key]` returns the value for that key
- **Trap**: if the key is missing, `mpp[5]` **creates** it with a default value (`0` for int) and returns that
    - so just *reading* with `[]` can grow the map
    - to check without inserting, use `find` or `count`

## find
```cpp
auto it = mpp.find(3);
cout << (*it).second;                 // 1   (value of key 3)
// or: it->second

auto it = mpp.find(5);                // key 5 absent -> mpp.end()
```
- `find(key)` returns an **iterator** to the entry
- If the key is not present, it returns `mpp.end()`, and dereferencing that is undefined behaviour
- Safe usage: `if (mpp.find(5) != mpp.end()) { ... }`
- Note the precedence: `*(it).second` from the screenshot won't compile as intended, write `(*it).second` or `it->second`

## lower_bound and upper_bound
```cpp
auto it = mpp.lower_bound(2);         // first entry with key >= 2
auto it = mpp.upper_bound(3);         // first entry with key >  3
```
- Work on the **keys**, same idea as in [[STL Set]]
- Return `mpp.end()` if there is no such key

## Same as Set / Vector
- `erase`, `swap`, `size`, `empty`, `count`, `clear`, `begin`, `end`, `rbegin`, `rend` work as before
- `erase(key)` removes by key, `erase(iterator)` removes that entry
- `count(key)` is only **0 or 1** (keys are unique)

## Things to Remember
- Sorted by **key**, not by value
- `[]` inserts missing keys, `find` / `count` don't
- Keys can't be modified in place, but the **values can**: `it->second = 5;`
- For descending keys: `map<int, int, greater<int>> mpp;`
- Need duplicate keys? Use [[STL Multimap]]
- Don't need sorting? [[STL Unordered Map]] is faster on average
- Typical uses: frequency counting, mapping names to values, grouping

## Complexity
| Operation | Complexity |
|---|---|
| `mpp[key]`, `insert`, `emplace` | $\mathcal{O}(\log n)$ |
| `find`, `count` | $\mathcal{O}(\log n)$ |
| `erase(key)` | $\mathcal{O}(\log n)$ |
| `erase(iterator)` | $\mathcal{O}(1)$ amortized |
| `lower_bound`, `upper_bound` | $\mathcal{O}(\log n)$ |
| `size`, `empty`, `swap` | $\mathcal{O}(1)$ |
| traversal | $\mathcal{O}(n)$ |
