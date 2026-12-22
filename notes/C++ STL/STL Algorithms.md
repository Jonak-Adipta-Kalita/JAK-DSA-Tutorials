# STL Algorithms
- Ready-made functions that work on a **range** `[first, last)`
- Header: `<algorithm>`

## sort()
- `sort(first, last)`: ascending by default, `last` is **excluded**

```cpp
sort(a, a + n);                     // array
sort(v.begin(), v.end());           // vector
sort(a + 2, a + 4);                 // only indexes 2 and 3
sort(a, a + n, greater<int>());     // descending
```

- e.g. `a = {5, 6, 4, 1, 3, 2}`, after `sort(a + 2, a + 4)` -> `{5, 6, 1, 4, 3, 2}`
- `greater<int>()` needs the `()`, it creates a **functor** object (see [[STL Functors]])

### Custom Comparator
**Task**: sort pairs by `second` (ascending), if `second` is the same, by `first` (**descending**)

```cpp
bool comp(pair<int, int> p1, pair<int, int> p2) {
    if (p1.second < p2.second) return true;
    if (p1.second > p2.second) return false;

    // second is the same
    if (p1.first > p2.first) return true;
    return false;
}
```

```cpp
pair<int, int> a[] = { {1, 2}, {2, 1}, {4, 1} };
int n = 3;

sort(a, a + n, comp);               // {4, 1}, {2, 1}, {1, 2}
```

- `true` means `p1` comes **before** `p2`

- `{4, 1}` and `{2, 1}` come before `{1, 2}` since `second`: `1 < 2`
- Between `{4, 1}` and `{2, 1}`, `second` ties, so the larger `first` goes first
- Pass `comp` without `()`, we are passing the function itself, not calling it

### Things to Remember
- For equal elements, the comparator **must return `false`**
    - so use `<` or `>`, never `<=` or `>=` (undefined behaviour)
- Without a comparator, pairs sort by `first`, then `second` (see [[STL Pair]])
- `sort()` is **not Stable**, use `stable_sort()` to keep the order of equal elements
- Works on arrays, [[STL Vector]] and [[STL Deque]] (needs random access)
    - [[STL List]] has its own `ls.sort()`

### Complexity
- `sort()`: $\mathcal{O}(n \log n)$ comparisons
- Usually implemented as **Introsort**: [[Quick Sort]] + Heap Sort + [[Insertion Sort]]

## __builtin_popcount()
- Counts the number of **set bits** (1s) in binary

```cpp
int num = 7;                              // 111
int cnt = __builtin_popcount(num);        // 3

long long big = 165786578687;
int cnt2 = __builtin_popcountll(big);     // use `ll` for long long
```

## next_permutation()
- Rearranges into the next **lexicographically** bigger order
- Returns `false` when there is no bigger one

```cpp
string s = "123";

do {
    cout << s << endl;                    // 123 132 213 231 312 321 (one per line)
} while (next_permutation(s.begin(), s.end()));
```

- To get **all** permutations, start sorted: `sort(s.begin(), s.end())`

## max_element()
- Returns an **iterator** to the largest element, so use `*` to get the value

```cpp
int maxi = *max_element(a, a + n);
```