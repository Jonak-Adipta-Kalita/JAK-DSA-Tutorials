# C++
- How to do the common things. Loops: [[Loops Across Languages]]

## Input
```cpp
int n;
cin >> n;
vector<int> a(n);
for (int &x : a) cin >> x;
string line;
getline(cin >> ws, line);
```
- Use `vector`, not `int a[n]` (not standard C++)

## Math
```cpp
int q = 17 / 5, r = 17 % 5;   // 3, 2
int p = abs(-13);
long long big = 1LL * 100000 * 100000;
```
- `/` rounds towards 0, so `-13 % 10` is `-3`
- `int` overflows past about $2 \times 10^9$

## Strings and Characters
```cpp
string s = "hello";
s += '!';
string part = s.substr(1, 3);      // (start, length)
bool found = s.find("ll") != string::npos;
int d = '7' - '0';
char next = 'A' + 2;
bool ok = isalnum((unsigned char)s[0]);
char low = tolower((unsigned char)s[0]);
```

## Arrays
```cpp
vector<int> v = {3, 1, 2};
v.push_back(4);
swap(v[0], v[1]);
reverse(v.begin(), v.end());
int hi = *max_element(v.begin(), v.end());
int total = accumulate(v.begin(), v.end(), 0);
```
- Pass `vector<int>&` to change the original

## Hash Map
```cpp
unordered_map<int, int> freq;
for (int x : v) freq[x]++;
if (freq.count(3)) cout << freq[3];
for (auto &[key, c] : freq) cout << key << " " << c << "\n";
```
- `freq[k]` inserts a missing key

## Sorting
```cpp
sort(v.begin(), v.end());
sort(v.begin(), v.end(), greater<int>());
sort(v.begin(), v.end(), [](int x, int y) { return x % 10 < y % 10; });
```
- `sort` is not stable, use `stable_sort` if needed
