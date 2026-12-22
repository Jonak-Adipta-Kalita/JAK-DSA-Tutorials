# STL Pair
- Stores **2 values** together (can be of different types)
- Header: `<utility>`
- Access with `.first` and `.second`

## Declaration and Access
```cpp
pair<int, int> p = {1, 3};
cout << p.first << " " << p.second;   // 1 3
```

## Nested Pair
- A pair can hold another pair, to store 3 (or more) values
```cpp
pair<int, pair<int, int>> p = {1, {3, 4}};
cout << p.first << " "
     << p.second.second << " "        // 4
     << p.second.first;               // 3
```
- Note the space in `> >` was needed before C++11, now `>>` is fine

## Array of Pairs
```cpp
pair<int, int> arr[] = { {1, 2}, {2, 5}, {5, 1} };
cout << arr[1].second;                // 5
```
- `arr[1]` is the pair `{2, 5}`, `.second` is `5`

## Things to Remember
- Other ways to create: `make_pair(1, 3)`
- **Comparison** is lexicographic: compares `first`, and only if equal, compares `second`
    - so `sort()` on pairs sorts by `first`, then by `second`
- Different types are allowed: `pair<string, int>`
- A pair is basically a tiny struct with two public members
- Creating, copying and accessing a pair is $\mathcal{O}(1)$
