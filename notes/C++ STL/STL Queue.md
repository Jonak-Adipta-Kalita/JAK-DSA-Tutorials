# STL Queue
- Follows **FIFO** (First In, First Out): the first element pushed is the first one removed
- Header: `<queue>`
- A **container adaptor** (default underlying container is [[STL Deque]])
- Elements are added at the **back** and removed from the **front**

## Operations
```cpp
queue<int> q;

q.push(1);                // {1}
q.push(2);                // {1, 2}
q.emplace(4);             // {1, 2, 4}

q.back() += 5;            // {1, 2, 9}   back() returns a reference, so it can be modified

cout << q.back();         // 9

// q is {1, 2, 9}
cout << q.front();        // 1

q.pop();                  // {2, 9}   removes the FRONT element

cout << q.front();        // 2
```
- `push(x)`: adds `x` at the back
- `emplace(x)`: constructs the element directly at the back
- `front()`: first element (next to be removed), doesn't remove it
- `back()`: last element (most recently added), doesn't remove it
- `pop()`: removes the **front** element, **doesn't return it**
- `size()`, `empty()`, `swap()`: same as [[STL Stack]]

## Things to Remember
- `front()` and `back()` return **references**, so `q.back() += 5` modifies the element in place
- **No indexing** (`q[i]` invalid) and **no iterators**, so you can't loop over a queue directly
    - to see all elements you have to `front()` + `pop()` one by one
- Calling `front()`, `back()` or `pop()` on an **empty** queue is undefined behaviour, check `empty()` first
- No `clear()` function, assign a new one instead: `q = queue<int>();`
- Typical uses: BFS, task scheduling, buffering, level order traversal of trees

## Stack vs Queue
| | Stack | Queue |
|---|---|---|
| Order | LIFO | FIFO |
| Add | `push` on top | `push` at back |
| Remove | `pop` from top | `pop` from front |
| Peek | `top()` | `front()` and `back()` |

## Complexity
| Operation | Complexity |
|---|---|
| `push`, `emplace`, `pop` | $\mathcal{O}(1)$ |
| `front`, `back` | $\mathcal{O}(1)$ |
| `size`, `empty`, `swap` | $\mathcal{O}(1)$ |
