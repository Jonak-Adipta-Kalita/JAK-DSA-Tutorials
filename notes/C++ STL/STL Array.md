# STL Array
- **Fixed size** array, contiguous memory
- Header: `<array>`
- Size is part of the type and can't change (unlike [[STL Vector]])

## Operations
### Declaring
```cpp
array<int, 5> a = {1, 2, 3};     // {1, 2, 3, 0, 0}
array<int, 5> b;                 // garbage values if declared inside a function
b.fill(10);                      // {10, 10, 10, 10, 10}
```

### Accessing
```cpp
cout << a[0] << a.at(1);         // 12
cout << a.front() << a.back();   // 10
cout << a.size();                // 5
```

## Same as Vector
- `begin`, `end`, `rbegin`, `rend`, `empty`, `swap`
- No `push_back`, `pop_back`, `insert`, `erase` or `clear`

## Complexity
| Operation | Complexity |
|---|---|
| `[]`, `at`, `front`, `back`, `size` | $\mathcal{O}(1)$ |
| `fill`, `swap` | $\mathcal{O}(n)$ |