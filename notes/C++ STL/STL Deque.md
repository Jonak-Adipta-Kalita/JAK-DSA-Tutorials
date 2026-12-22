# STL Deque
- **Double ended queue**: elements can be added / removed efficiently at **both** ends
- Header: `<deque>`
- Pronounced "deck"

## Declaration and Operations
```cpp
deque<int> dq;

dq.push_back(1);          // {1}
dq.emplace_back(2);       // {1, 2}
dq.push_front(4);         // {4, 1, 2}
dq.emplace_front(3);      // {3, 4, 1, 2}

dq.pop_back();            // {3, 4, 1}
dq.pop_front();           // {4, 1}

dq.back();                // 1  (last element)
dq.front();               // 4  (first element)
```
- `pop_back()` / `pop_front()` remove the element but **don't return it**
- `back()` / `front()` just look at the element, they don't remove it

## Same as Vector
- These work exactly the same as in [[STL Vector]]
    - `begin`, `end`, `rbegin`, `rend`
    - `clear`, `insert`, `erase`, `size`, `empty`, `swap`
    - `dq[i]`, `dq.at(i)`

## Things to Remember
- Supports **random access** like a vector: `dq[i]` is $\mathcal{O}(1)$
- Memory is stored in several chunks (blocks), **not** one contiguous array
    - so it can grow at both ends without shifting everything
- Use it when you need fast insertion / removal at the **front** (vector is $\mathcal{O}(n)$ there)
- It is the default underlying container of [[STL Stack]] and [[STL Queue]]
- Slightly slower than vector for plain traversal, and uses more memory

## Complexity
| Operation | Complexity |
|---|---|
| `push_front`, `push_back`, `pop_front`, `pop_back` | $\mathcal{O}(1)$ |
| `dq[i]`, `at`, `front`, `back` | $\mathcal{O}(1)$ |
| `size`, `empty`, `swap` | $\mathcal{O}(1)$ |
| `insert` / `erase` in the middle | $\mathcal{O}(n)$ |
| `clear` | $\mathcal{O}(n)$ |

## Vector vs List vs Deque
|                          | Vector                     | List                                 | Deque            |
| ------------------------ | -------------------------- | ------------------------------------ | ---------------- |
| Random access `[i]`      | $\mathcal{O}(1)$           | not available                        | $\mathcal{O}(1)$ |
| Insert / erase at front  | $\mathcal{O}(n)$           | $\mathcal{O}(1)$                     | $\mathcal{O}(1)$ |
| Insert / erase at back   | $\mathcal{O}(1)$ amortized | $\mathcal{O}(1)$                     | $\mathcal{O}(1)$ |
| Insert / erase in middle | $\mathcal{O}(n)$           | $\mathcal{O}(1)$ at a known position | $\mathcal{O}(n)$ |
| Memory                   | contiguous                 | scattered nodes                      | chunks           |