# STL Unordered Set
- Stores **unique** elements, like [[STL Set]], but in **no particular order**
- Header: `<unordered_set>`
- Implemented as a **hash table**, which is why the average complexity is better than set

## Declaration
```cpp
unordered_set<int> st;
```
- Insert, erase, find, count and the rest are used exactly as in [[STL Set]]
```cpp
st.insert(1);
st.emplace(2);
st.insert(2);                          // duplicate, ignored

if (st.find(2) != st.end()) { }        // check presence
int cnt = st.count(1);                 // 0 or 1
st.erase(1);                           // erase by value
```

## Same as Set
- `insert`, `emplace`, `erase`, `find`, `count`, `size`, `empty`, `swap`, `begin`, `end`

### NOT Available
- `lower_bound()` and `upper_bound()` **do not work**, because the elements aren't stored in sorted order
- `rbegin()` and `rend()` are also not available (the iterators only move forward)

## Things to Remember
- **No order**: looping over it can give the elements in any order, and the order may change after inserts
- **Better complexity than set in most cases**: $\mathcal{O}(1)$ average, except when **collisions** happen
    - collision: different values land in the same bucket, and the operations slow down
    - worst case, when almost everything collides, becomes $\mathcal{O}(n)$
- Use it when you only need to know "is it present?" and don't care about order
- Use [[STL Set]] when you need sorted order, `lower_bound` / `upper_bound`, or a guaranteed $\mathcal{O}(\log n)$
- Need duplicates? There is `unordered_multiset`, which works the same way but allows repeats
- In competitive programming, anti-hash test cases can push it to the worst case, set is the safer choice there
- Elements can't be modified in place, erase and insert instead
- Custom types like `pair<int,int>` have no default hash, so you must write one (a plain `set` works without it)

## Complexity
| Operation | Average | Worst |
|---|---|---|
| `insert`, `emplace` | $\mathcal{O}(1)$ | $\mathcal{O}(n)$ |
| `find`, `count` | $\mathcal{O}(1)$ | $\mathcal{O}(n)$ |
| `erase` | $\mathcal{O}(1)$ | $\mathcal{O}(n)$ |
| `size`, `empty`, `swap` | $\mathcal{O}(1)$ | $\mathcal{O}(1)$ |
| traversal | $\mathcal{O}(n)$ | $\mathcal{O}(n)$ |

## Set vs Multiset vs Unordered Set
| | Set | Multiset | Unordered Set |
|---|---|---|---|
| Duplicates | no | yes | no |
| Sorted | yes | yes | no |
| Structure | balanced BST | balanced BST | hash table |
| Insert / find / erase | $\mathcal{O}(\log n)$ | $\mathcal{O}(\log n)$ | $\mathcal{O}(1)$ average |
| `lower_bound` / `upper_bound` | yes | yes | no |
