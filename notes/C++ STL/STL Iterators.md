# STL Iterators
- **Pointer-like** objects used to walk through containers
- `*it` gives the value, `it++` moves to the next element

## Basics
```cpp
vector<int> v = {20, 10, 15};

for (auto it = v.begin(); it != v.end(); it++) {
    cout << *it << " ";          // 20 10 15
}
```
- `end()` is **one past** the last element, never dereference it
- `rbegin()` / `rend()` go backwards

## Types
| Type | Moves | Containers |
|---|---|---|
| **Random Access** | `it + k`, `it - k` | Vector, Array, Deque |
| **Bidirectional** | `it++`, `it--` | List, Set, Map (and multi versions) |
| **Forward** | `it++` | Unordered containers (at least) |

- Stack, Queue and Priority Queue have **no iterators**

## Helper Functions
```cpp
auto it = v.begin();
advance(it, 2);                  // moves `it` itself, points to 15
auto nx = next(v.begin(), 1);    // returns a new iterator, points to 10
auto pv = prev(v.end());         // points to 15
int d = distance(v.begin(), v.end());   // 3
```

## Things to Remember
- Modifying a container can make old iterators **invalid**