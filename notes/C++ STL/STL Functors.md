# STL Functors
- **Objects that behave like functions**, by defining `operator()`
- Built-in ones are in `<functional>`

## Built-in
| Functor | Does |
|---|---|
| `less<int>` | `a < b` |
| `greater<int>` | `a > b` |
| `plus<int>` | `a + b` |
| `multiplies<int>` | `a * b` |

## Usage
```cpp
sort(v.begin(), v.end(), greater<int>());              // object, needs ()
priority_queue<int, vector<int>, greater<int>> pq;     // type, no ()
```

## Custom Functor
```cpp
struct Comp {
    bool operator()(int a, int b) const {
        return a > b;
    }
};

sort(v.begin(), v.end(), Comp());      // descending
set<int, Comp> st;                     // descending set
```
- See the custom comparator in [[STL Algorithms]]