# Go
- How to do the common things. Loops: [[Loops Across Languages]]

## Input
```go
var n int
fmt.Scan(&n)
a := make([]int, n)
for i := range a {
    fmt.Scan(&a[i])
}
```
- `fmt.Scan` is slow for big input, use `bufio`

## Math
```go
q, r := 17/5, 17%5   // 3, 2
p := x
if p < 0 {
    p = -p
}
```
- `/` rounds towards 0, `%` can be negative
- No built-in integer `abs`

## Strings and Characters
```go
s := "hello"
part := s[1:4]              // bytes [start, end)
b := []byte(s)              // editable copy
d := int('7' - '0')
next := 'A' + 2             // a rune
ok := unicode.IsLetter(rune(s[0]))
low := strings.ToLower(s)
found := strings.Contains(s, "ll")
```
- `len(s)` counts bytes, use `[]rune(s)` for non-ASCII
- Build long strings with `strings.Builder`

## Arrays
```go
v := []int{3, 1, 2}
v = append(v, 4)
v[0], v[1] = v[1], v[0]
slices.Reverse(v)
hi := slices.Max(v)
```
- A slice shares its data with the original

## Hash Map
```go
freq := map[int]int{}
for _, x := range v {
    freq[x]++
}
c, ok := freq[3]
for key, c := range freq {
    fmt.Println(key, c)
}
```
- Map iteration order is **random**

## Sorting
```go
slices.Sort(v)
sort.Slice(v, func(i, j int) bool { return v[i] > v[j] })
```
- `slices` needs Go 1.21+
