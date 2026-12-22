# STL Vector
- **Dynamic array**: contiguous memory, but the size can grow and shrink
- Header: `<vector>`

## Declaration
```cpp
vector<int> v;               // empty vector
vector<int> v(5, 100);       // 5 elements, all 100  -> {100,100,100,100,100}
vector<int> v(5);            // 5 elements, all 0 (value initialized)
vector<int> v1(5, 20);       // {20,20,20,20,20}
vector<int> v2(v1);          // copy of v1
```
- `vector<int> v(5, 100)`: first number is the **size**, second is the **fill value**
- `v(5)` gives zeros for `int`, not garbage values
- (the snippets reuse the name `v` to show alternatives, you can't redeclare it in the same scope)

## Adding Elements
```cpp
vector<int> v;
v.push_back(1);              // {1}
v.emplace_back(2);           // {1, 2}
```
- **push_back**: builds the element first, then copies / moves it in
- **emplace_back**: constructs the element **directly inside** the vector, usually a bit faster

### Vector of Pairs
```cpp
vector<pair<int, int>> vec;

vec.push_back({1, 2});       // needs braces, builds the pair first
vec.emplace_back(1, 2);      // NO braces, passes the arguments to the pair's constructor
```
- Difference to remember: `push_back({1, 2})` vs `emplace_back(1, 2)`

## Iterators
- An iterator is like a **pointer** to an element of the container
- Example vector used below: `v = {20, 10, 15, 6, 7}`

```cpp
vector<int>::iterator it = v.begin();   // points to 20

it++;
cout << *(it) << " ";                   // 10

it = it + 2;
cout << *(it) << " ";                   // 6   (moved 2 steps ahead)
```
- `*it`: dereference, gives the value the iterator points to
- `it++` / `it--`: next / previous element
- `it + k`: jump `k` elements ahead (works for vector because memory is contiguous)

### begin, end, rbegin, rend
```cpp
vector<int>::iterator it = v.end();               // one PAST the last element
vector<int>::reverse_iterator rit = v.rbegin();   // points to 7 (the last element)
vector<int>::reverse_iterator rend = v.rend();    // one BEFORE the first element
```
| Function | Points to (for `{20,10,15,6,7}`) |
|---|---|
| `v.begin()` | `20` (first element) |
| `v.end()` | position after `7`, **never dereference** |
| `v.rbegin()` | `7` (last element), moving with `++` goes backwards |
| `v.rend()` | position before `20`, **never dereference** |

- `end()` and `rend()` are "just outside" markers, used as stopping points in loops
- `rbegin()` / `rend()` return a **reverse_iterator**, so assigning them to `vector<int>::iterator` (as in the video) won't compile, `auto` avoids the issue
- For a reverse iterator, `it++` moves towards the **front** of the vector

### Accessing Elements Without Iterators
```cpp
cout << v[0] << " " << v.at(0);   // 20 20
cout << v.back() << " ";          // 7  (last element)
```
- `v[i]`: no bounds checking (undefined behaviour if out of range)
- `v.at(i)`: checks bounds and throws `out_of_range` if invalid, slightly slower
- `v.front()`: first element, `v.back()`: last element

### Looping Over a Vector
```cpp
// 1) explicit iterator type
for (vector<int>::iterator it = v.begin(); it != v.end(); it++) {
    cout << *(it) << " ";
}

// 2) auto (same thing, less typing)
for (auto it = v.begin(); it != v.end(); it++) {
    cout << *(it) << " ";
}

// 3) range-based for loop (cleanest)
for (auto it : v) {
    cout << it << " ";        // no * here, `it` is the VALUE, not an iterator
}
```
- Output for `{20,10,15,6,7}`: `20 10 15 6 7` (same for all three)
- Condition is `it != v.end()`, not `<`, because `!=` works for every container (list, set, map ...) while `<` doesn't
- `auto` lets the compiler deduce the type, preferred in practice
- In the range-based loop, `it` is just a name, it holds each **element** (a copy), so you print `it`, not `*it`
    - use `auto& x : v` to modify elements or avoid copies
    - use `const auto& x : v` to avoid copies while read-only
- More in [[STL Iterators]]

## Erase
- Removes elements, takes **iterators** (not indexes), so use `v.begin() + index`

```cpp
// v = {10, 20, 12, 23}
v.erase(v.begin() + 1);                  // {10, 12, 23}   removes ONE element (index 1)

// v = {10, 20, 12, 23, 35}
v.erase(v.begin() + 2, v.begin() + 4);   // {10, 20, 35}   removes a RANGE
```
- `erase(pos)`: removes the element at `pos`
- `erase(start, end)`: removes the range **[start, end)**
    - `start` is included, `end` is **excluded**
    - above: indexes 2 and 3 (`12`, `23`) are removed, index 4 (`35`) stays
- Elements after the erased part shift left, so it is $\mathcal{O}(n)$

## Insert
```cpp
vector<int> v(2, 100);                            // {100, 100}

v.insert(v.begin(), 300);                         // {300, 100, 100}
v.insert(v.begin() + 1, 2, 10);                   // {300, 10, 10, 100, 100}

vector<int> copy(2, 50);                          // {50, 50}
v.insert(v.begin(), copy.begin(), copy.end());    // {50, 50, 300, 10, 10, 100, 100}
```

| Form | What it does |
|---|---|
| `insert(pos, x)` | inserts one value `x` **before** `pos` |
| `insert(pos, count, x)` | inserts `x`, `count` times, before `pos` |
| `insert(pos, first, last)` | inserts the range `[first, last)` from another container, before `pos` |

- Insert goes **before** the given position
- Elements after the position shift right, so it is $\mathcal{O}(n)$
- Inserting a range works with any container's iterators, e.g. from another vector

## Other Useful Functions
```cpp
cout << v.size();        // number of elements, e.g. 2 for {10, 20}

v.pop_back();            // {10, 20} -> {10}   removes the last element

// v1 = {10, 20}, v2 = {30, 40}
v1.swap(v2);             // v1 = {30, 40}, v2 = {10, 20}

v.clear();               // erases the entire vector (size becomes 0)

cout << v.empty();       // 1 (true) if the vector has no elements
```
- `size()`: number of elements
- `pop_back()`: removes the last element, doesn't return it
- `swap()`: exchanges the contents of two vectors, $\mathcal{O}(1)$ (swaps internal pointers, no element copying)
- `clear()`: removes all elements, size becomes 0 (the capacity usually stays)
- `empty()`: returns `true` if size is 0
    - prefer `v.empty()` over `v.size() == 0`, it reads better

## Common Operations and Complexity
| Operation | Complexity |
|---|---|
| `v[i]`, `v.at(i)`, `front`, `back` | $\mathcal{O}(1)$ |
| `size`, `empty` | $\mathcal{O}(1)$ |
| `begin`, `end`, `rbegin`, `rend` | $\mathcal{O}(1)$ |
| `push_back`, `emplace_back` | $\mathcal{O}(1)$ amortized |
| `pop_back` | $\mathcal{O}(1)$ |
| `swap` | $\mathcal{O}(1)$ |
| `insert` / `erase` in the middle or front | $\mathcal{O}(n)$ (elements shift) |
| `insert` / `erase` at the end | $\mathcal{O}(1)$ (amortized for insert) |
| `clear` | $\mathcal{O}(n)$ |
| search (unsorted) | $\mathcal{O}(n)$ |
| looping over all elements | $\mathcal{O}(n)$ |

## Things to Remember
- **size vs capacity**
    - size: elements currently stored, capacity: space allocated
    - when full, capacity grows (usually doubles) and elements get copied, which is why `push_back` is *amortized* $\mathcal{O}(1)$ (see Amortized Analysis in [[Runtime Complexity]])
- Space is $\mathcal{O}(n)$ (see [[Space Complexity]])
- Inserting at the front is slow, use [[STL Deque]] if you need that often
- Pass vectors by reference (`vector<int>& v`) to avoid copying the whole thing
- Iterators can become **invalid** after `push_back` / `insert` / `erase` (the vector may reallocate or shift), so don't reuse an old iterator after modifying
- `erase` and `insert` take iterators, never plain indexes: `v.erase(v.begin() + i)`, not `v.erase(i)`
