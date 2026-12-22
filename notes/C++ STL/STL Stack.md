# STL Stack
- Follows **LIFO** (Last In, First Out): the last element pushed is the first one removed
- Header: `<stack>`
- A **container adaptor**: a restricted interface over another container (default is [[STL Deque]])
- Only the **top** element is accessible

## Operations
```cpp
stack<int> st;

st.push(1);               // {1}
st.push(2);               // {2, 1}
st.push(3);               // {3, 2, 1}
st.push(3);               // {3, 3, 2, 1}
st.emplace(5);            // {5, 3, 3, 2, 1}   (top is on the left)

cout << st.top();         // 5      ** st[2] is invalid **

st.pop();                 // {3, 3, 2, 1}

cout << st.top();         // 3
cout << st.size();        // 4
cout << st.empty();       // 0 (false)

stack<int> st1, st2;
st1.swap(st2);            // exchanges the contents
```
- `push(x)`: puts `x` on top
- `emplace(x)`: constructs the element directly on top
- `top()`: returns the top element, doesn't remove it
- `pop()`: removes the top element, **doesn't return it**
- `size()`: number of elements
- `empty()`: `true` if there are no elements
- `swap()`: swaps contents with another stack of the same type

## Things to Remember
- **No indexing** (`st[2]` is invalid), **no iterators**, so you can't loop over a stack directly
    - to see all elements you have to `pop` them one by one
- Calling `top()` or `pop()` on an **empty** stack is undefined behaviour, check `empty()` first
- No `clear()` function, to empty it keep popping or assign a new one: `st = stack<int>();`
- Typical uses: undo / redo, bracket matching, DFS (iterative), expression evaluation, recursion simulation

## Complexity
| Operation | Complexity |
|---|---|
| `push`, `emplace`, `pop`, `top` | $\mathcal{O}(1)$ |
| `size`, `empty` | $\mathcal{O}(1)$ |
| `swap` | $\mathcal{O}(1)$ |
