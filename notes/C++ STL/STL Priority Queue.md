# STL Priority Queue
- A queue where the element with the **highest priority** is always at the top (by default, the **largest** value)
- Header: `<queue>`
- A **container adaptor** (default underlying container is [[STL Vector]]), implemented as a **heap**
- Not FIFO: the order of removal depends on the values, not on insertion order

## Max Heap (default)
```cpp
priority_queue<int> pq;

pq.push(5);               // {5}
pq.push(2);               // {5, 2}
pq.push(8);               // {8, 5, 2}
pq.emplace(10);           // {10, 8, 5, 2}

cout << pq.top();         // 10   (largest)

pq.pop();                 // {8, 5, 2}   removes the largest

cout << pq.top();         // 8
```
- The `{...}` in the comments shows the logical order (largest first), the real internal heap layout is different
- `size()`, `empty()`, `swap()`: same as the others ([[STL Stack]], [[STL Queue]])

## Min Heap
```cpp
priority_queue<int, vector<int>, greater<int>> pq;

pq.push(5);               // {5}
pq.push(2);               // {2, 5}
pq.push(8);               // {2, 5, 8}
pq.emplace(10);           // {2, 5, 8, 10}

cout << pq.top();         // 2   (smallest)
```
- Syntax: `priority_queue<type, container, comparator>`
    - `type`: element type
    - `container`: underlying container, `vector<int>`
    - `comparator`: `greater<int>` makes the **smallest** element the top
- You must write all three parts to use `greater<int>`, you can't skip the middle one

| | Declaration | `top()` gives |
|---|---|---|
| Max Heap | `priority_queue<int> pq;` | largest |
| Min Heap | `priority_queue<int, vector<int>, greater<int>> pq;` | smallest |

## Things to Remember
- `top()` gives the highest priority element, doesn't remove it
- `pop()` removes the top element, **doesn't return it**
- **No indexing** and **no iterators**, so you can't loop over it directly
- Calling `top()` or `pop()` on an **empty** priority queue is undefined behaviour, check `empty()` first
- Works with pairs too: compares `first`, then `second` (see [[STL Pair]])
- Typical uses: [[Dijkstra]]'s algorithm, k largest / smallest elements, heap sort, task scheduling, merging sorted lists
- Trick for a min heap with numbers: push the negative values into a max heap

## Complexity
| Operation | Complexity |
|---|---|
| `push`, `emplace` | $\mathcal{O}(\log n)$ |
| `pop` | $\mathcal{O}(\log n)$ |
| `top` | $\mathcal{O}(1)$ |
| `size`, `empty`, `swap` | $\mathcal{O}(1)$ |
