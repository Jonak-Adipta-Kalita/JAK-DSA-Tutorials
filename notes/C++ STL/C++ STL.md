# C++ STL (Standard Template Library)

- Library of ready-made **generic** (template based) data structures and algorithms
- 4 main parts
    - **Containers**: store data
    - **Iterators**: pointer-like objects used to walk through containers
    - **Algorithms**: sort, binary_search, reverse, max_element ...
    - **Functors**: objects that behave like functions
- Templates mean the type goes in `< >`: `vector<int>`, `pair<int, int>`
- Header: `#include <bits/stdc++.h>` (includes everything, mostly used in competitive programming) or the specific header, e.g. `<vector>`, `<utility>`
- Complexity of each operation: see [[Complexity Analysis]], [[Runtime Complexity]]

## Map of Contents
- Utilities
    - [[STL Pair]]
    - [[STL Tuple]]

- Sequence Containers
    - [[STL Vector]]
    - [[STL List]]
    - [[STL Deque]]
    - [[STL Array]]

- Container Adaptors
    - [[STL Stack]]
    - [[STL Queue]]
    - [[STL Priority Queue]]

- Associative Containers (ordered, tree based)
    - [[STL Set]]
    - [[STL Multiset]]
    - [[STL Map]]
    - [[STL Multimap]]

- Unordered Containers (hash based)
    - [[STL Unordered Set]]
    - [[STL Unordered Map]]

- [[STL Iterators]]

- [[STL Algorithms]]

- [[STL Functors]]