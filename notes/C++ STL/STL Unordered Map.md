# STL Unordered Map
- Stores **key → value** pairs with **unique keys**, but in **no particular order**
- Header: `<unordered_map>`
- Implemented as a **hash table**
- Same relationship to [[STL Map]] as [[STL Unordered Set]] has to [[STL Set]]

## Declaration and Use
```cpp
unordered_map<int, int> mpp;

mpp[1] = 2;
mpp.emplace(3, 1);
mpp.insert({2, 4});

for (auto it : mpp) {
    cout << it.first << " " << it.second << endl;   // order is NOT guaranteed
}

cout << mpp[1];                       // 2
auto it = mpp.find(3);                // iterator, or end() if absent
```
- All the functions work as in [[STL Map]]: `[]`, `insert`, `emplace`, `find`, `count`, `erase`, `size`, `empty`, `swap`, `clear`
- `mpp[key]` on a missing key still **creates** it with a default value, same trap as map

## NOT Available
- `lower_bound()` and `upper_bound()` do not work, because there is no sorted order
- `rbegin()` and `rend()` are not available

## Things to Remember
- **No order**: traversal can give the entries in any order
- **Better complexity than map in most cases**: $\mathcal{O}(1)$ average, except when **collisions** happen, then it can degrade to $\mathcal{O}(n)$
- Keys of type `pair<int,int>` (or vectors, etc.) **don't work by default**, because C++ has no built in hash for them
    - use [[STL Map]], or write a custom hash function
- Typical uses: frequency counting, fast lookup, two-sum style problems
- In competitive programming, anti-hash test cases can force the worst case, so map is the safer choice there
- Need duplicate keys unordered? There is `unordered_multimap`

## Complexity
| Operation | Average | Worst |
|---|---|---|
| `[]`, `insert`, `emplace` | $\mathcal{O}(1)$ | $\mathcal{O}(n)$ |
| `find`, `count` | $\mathcal{O}(1)$ | $\mathcal{O}(n)$ |
| `erase` | $\mathcal{O}(1)$ | $\mathcal{O}(n)$ |
| `size`, `empty`, `swap` | $\mathcal{O}(1)$ | $\mathcal{O}(1)$ |
| traversal | $\mathcal{O}(n)$ | $\mathcal{O}(n)$ |

## Map vs Multimap vs Unordered Map
| | Map | Multimap | Unordered Map |
|---|---|---|---|
| Duplicate keys | no | yes | no |
| Sorted by key | yes | yes | no |
| Structure | balanced BST | balanced BST | hash table |
| `[]` operator | yes | **no** | yes |
| Insert / find / erase | $\mathcal{O}(\log n)$ | $\mathcal{O}(\log n)$ | $\mathcal{O}(1)$ average |
| `lower_bound` / `upper_bound` | yes | yes | no |
