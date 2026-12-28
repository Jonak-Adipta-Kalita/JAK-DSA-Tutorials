# Palindrome Check
- "*A Palindrome reads the **same forwards and backwards***"
    - "racecar", "abba", 121 -> **Yes**
    - "hello", 123 -> **No**
- $n$ -> length of the String, indices $0$ to $n-1$
- **Mirror** of index $i$ is $n-1-i$

## 1. Brute Force
- Check *every* index against its Mirror
```
function isPalindrome(s):
    n = length(s)
    result = true
    for i = 0 to n - 1:
        if s[i] != s[n - 1 - i]:
            result = false
    return result
```
- **Time**: $O(n)$ | **Space**: $O(1)$
- Wasteful: each pair gets compared *twice*, and it doesn't stop early

## 2. String Reversal
```
function isPalindrome(s):
    rev = empty list of characters
    for i = length(s) - 1 down to 0:
        rev.append(s[i])
    return rev == characters of s
```
- **Time**: $O(n)$ | **Space**: $O(n)$
- **\*** Doing `rev = rev + s[i]` on an *immutable* String can cost $O(n^2)$

## 3. Two Pointers (Best)
- One Pointer at each end, move **inwards**, stop at the first mismatch
```
function isPalindrome(s):
    left = 0
    right = length(s) - 1
    while left < right:
        if s[left] != s[right]:
            return false
        left = left + 1
        right = right - 1
    return true
```
- **Dry Run** ("racecar"):

| `left` | `right` | Compare |
|---|---|---|
| 0 | 6 | r = r |
| 1 | 5 | a = a |
| 2 | 4 | c = c |
| 3 | 3 | stop -> **Palindrome** |

- **Time**: $O(n)$ | **Space**: $O(1)$

## 4. Recursion
- Same as Two Pointers, see [[Recursion#Parameterized Recursion]]
```
function isPalindrome(s, left, right):
    if left >= right: return true
    if s[left] != s[right]: return false
    return isPalindrome(s, left + 1, right - 1)
```
- **Time**: $O(n)$ | **Space**: $O(n)$, coz of the [[Recursion#Call Stack|Call Stack]]

## For Numbers
- No need to convert to a String, see [[Digits & Bases]]

### Reverse the whole Number
```
function isPalindrome(x):
    if x < 0: return false
    original = x, rev = 0
    while x > 0:
        rev = rev * 10 + (x % 10)
        x = floor(x / 10)
    return rev == original
```
- **\*** `rev` can *overflow*

### Reverse only Half
```
function isPalindrome(x):
    if x < 0: return false
    if x % 10 == 0 and x != 0: return false
    rev = 0
    while x > rev:
        rev = rev * 10 + (x % 10)
        x = floor(x / 10)
    return x == rev or x == floor(rev / 10)    // even or odd no. of digits
```
- **Time**: $O(\log_{10} x)$ | **Space**: $O(1)$
- No overflow problem

## Ignoring Case and Symbols
- e.g. "A man, a plan, a canal: Panama" -> **Yes**
```
left = 0, right = length(s) - 1
while left < right:
    if s[left] is not letter or digit:
        left = left + 1
    else if s[right] is not letter or digit:
        right = right - 1
    else if lowercase(s[left]) != lowercase(s[right]):
        return false
    else:
        left = left + 1, right = right - 1
return true
```

## Compare
| Method       | Time   | Extra Space |
| ------------ | ------ | ----------- |
| Brute Force  | $O(n)$ | $O(1)$      |
| Reversal     | $O(n)$ | $O(n)$      |
| Two Pointers | $O(n)$ | $O(1)$      |
| Recursion    | $O(n)$ | $O(n)$      |


## Related
- [[Two Pointers]]
- [[Strings]]
