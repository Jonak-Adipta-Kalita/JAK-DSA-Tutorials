# Strings
- An [[Arrays|array]] of characters | **\*** *Immutable* in Python, Go and TypeScript, mutable in C++

## Reverse
- Swap with [[Two Pointers]] (convert to a character list first if immutable)

## Largest Odd Number (substring of a digit string)
- A number is odd if its **last digit** is odd
```
j = last index with an odd digit      // none -> return ""
i = first index <= j that is not '0'
return s[i .. j]
```
- $O(n)$

## Longest Common Prefix
- **Vertical Scan**: compare column by column against the first word
```
for i = 0 to length(first) - 1:
    for word in words:
        if i == length(word) or word[i] != first[i]:
            return first[0 .. i-1]
return first
```
- $O(\text{total characters})$
- **Sort Trick**: sort the words, compare only *first* and *last* -> costs a sort, so slower

## Isomorphic Strings
- "egg" / "add" -> yes | "foo" / "bar" -> no
- Mapping must be **one to one**, so keep *two* maps
```
if length differs: return false
for i:
    a = s[i], b = t[i]
    if a in st and st[a] != b: return false
    if b in ts and ts[b] != a: return false
    st[a] = b, ts[b] = a
return true
```
- $O(n)$, see [[Hashing Techniques]]

## Rotate String
- "abcde" -> "cdeab" is a rotation
- **Brute**: try all $n$ rotations `s[i..] + s[..i]`, for $i = 0$ to $n-1$ -> $O(n^2)$
- **Better**: `length equal and t is inside s + s`
    - Cost depends on the substring search (can be $O(n^2)$, $O(n)$ with KMP)

## Valid Anagram
- Same letters, same counts: "listen" / "silent"
- **Sort** both and compare -> $O(n \log n)$
- **Count**: `+1` for `s`, `-1` for `t`, all must end at 0 -> $O(n)$
- Check lengths first

## Sort Characters by Frequency
- *Not solved yet in my problems*
- Count with a map -> order by count (high first) -> write each char `count` times
- **Faster**: Buckets, where index = frequency, read from high to low -> $O(n)$
