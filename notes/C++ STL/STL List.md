# STL List
- **Doubly linked list**: each element sits in its own node, with pointers to the previous and next node
- Header: `<list>`
- Unlike [[STL Vector]], memory is **not contiguous**

## Declaration and Adding Elements
```cpp
list<int> ls;

ls.push_back(2);          // {2}
ls.emplace_back(4);       // {2, 4}

ls.push_front(5);         // {5, 2, 4}
ls.emplace_front(1);      // {1, 5, 2, 4}
```
- `push_back` / `emplace_back`: add at the **end**
- `push_front` / `emplace_front`: add at the **front**
- `emplace_*` constructs the element in place, `push_*` builds it first and then moves / copies it in
- `emplace_front` needs the value as an argument (the screenshot shows it empty, that is a typo from the video)

## Same as Vector
- These work exactly the same as in [[STL Vector]]
    - `begin`, `end`, `rbegin`, `rend`
    - `clear`, `insert`, `erase`, `size`, `empty`, `swap`
    - `front`, `back`, `pop_back`
- Extra: `pop_front()` removes the first element

## Things to Remember
- **No random access**: `ls[i]` and `ls.at(i)` do not exist, and `it + 2` does not compile
    - move with `it++` repeatedly, or use `next(it, 2)` / `advance(it, 2)` (both $\mathcal{O}(k)$)
- Inserting / erasing at a known position is $\mathcal{O}(1)$ (only pointers change, no shifting)
    - but **finding** that position is $\mathcal{O}(n)$
- Iterators stay valid after insert / erase of other elements (unlike vector)
- Extra memory per element for the two pointers, and poor cache performance
- Has its own member functions: `ls.sort()`, `ls.reverse()`, `ls.remove(x)`, `ls.unique()`, `ls.splice(...)`

## Complexity
| Operation | Complexity |
|---|---|
| `push_front`, `push_back`, `pop_front`, `pop_back` | $\mathcal{O}(1)$ |
| `front`, `back`, `size`, `empty`, `swap` | $\mathcal{O}(1)$ |
| `insert` / `erase` at an iterator | $\mathcal{O}(1)$ |
| access / search the k-th element | $\mathcal{O}(n)$ |
| `clear` | $\mathcal{O}(n)$ |
