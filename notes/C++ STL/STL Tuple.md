# STL Tuple
- Stores **any number of values** together (can be of different types)
- Like [[STL Pair]], but not limited to 2
- Header: `<tuple>`

## Operations
### Declaring and Accessing
```cpp
tuple<int, char, string> t = {1, 'a', "hi"};

cout << get<0>(t);        // 1
cout << get<2>(t);        // hi
```
- The index inside `get< >` must be known at **compile time**, so `get<i>(t)` in a normal loop won't work

### Modifying and Unpacking
```cpp
get<0>(t) = 5;            // get returns a reference

auto [x, y, z] = t;       // C++17, x = 5, y = 'a', z = "hi"
```

## Things to Remember
- Comparison is **lexicographic**: first value, then second, and so on
- For only 2 values, `pair` is simpler