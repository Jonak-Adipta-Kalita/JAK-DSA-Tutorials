# Recursion
- "*A Function **calling itself**, directly or through another Function*"
    - **Direct** -> `f` calls `f`
    - **Indirect** -> `f` calls `g`, `g` calls `f`
- Each call works on a **smaller** version of the same Task

## Parts
- **Base Case** -> when to *stop*
- **Recursive Case** -> the Function calls itself
- **Progress** -> every call moves *closer* to the Base Case

```
function f(n):
    if n <= 0:          // Base Case
        return
    work(n)
    f(n - 1)            // Recursive Call, with Progress
```

## Call Stack
- "*Memory that keeps track of calls which have **started but not finished***"
- Every call gets its own **Stack Frame**: parameters, local variables, where to resume
- New call -> frame is **pushed**, caller *pauses*
- Call returns -> frame is **popped**, caller *resumes from the next line*
- **Last In, First Out**

```
f(3)
  f(2)
    f(1)
      f(0)      // Base Case, deepest point
    back in f(1)
  back in f(2)
back in f(3)
```
- **Stack Unwinding** -> the waiting calls finishing in *reverse order*
- **\*** `return` ends only the **current** call, not all of them

## Head vs Tail Recursion
- Depends on *where* the work is, compared to the Recursive Call

| | **Tail** | **Head** |
|---|---|---|
| Recursive Call is | the **last** thing done | done **before** the work |
| Work happens | while going *down* | while coming *back up* |
| Order of work for `f(3)` | 3, 2, 1 | 1, 2, 3 |

```
function tail(n):
    if n <= 0: return
    work(n)
    tail(n - 1)
```
```
function head(n):
    if n <= 0: return
    head(n - 1)
    work(n)
```
- **Tail Call Optimization**: Compiler *may* reuse one frame for a Tail Call
    - **\*** C++ does *not guarantee* it, Python does not do it

## Passing Information
### Parameterized Recursion
- Information for the next step is passed **through the Parameters**
- A Parameter can stay *fixed*, count *up* or count *down*
```
function f(current, limit):
    if current > limit: return
    work(current)
    f(current + 1, limit)
```

### Accumulator
- A Parameter that carries the **result so far**, returned at the Base Case
```
function f(n, result):
    if n <= 0: return result
    return f(n - 1, combine(result, n))
```

### Functional Recursion
- Each call **returns** a value, and the caller builds on it
```
function f(n):
    if n <= 0: return baseValue
    return combine(n, f(n - 1))
```

| | Parameterized (Accumulator) | Functional |
|---|---|---|
| Result is built | going *down* | coming *back up* |
| Result travels in | a Parameter | the Return Value |

## Linear vs Tree Recursion
- **Linear** -> at most *one* Recursive Call per call, forms a **Chain**
- **Tree** -> *more than one*, forms **Branches**
```
function f(n):
    if n <= 0: return
    f(n - 1)
    f(n - 1)
```
- **Recursion Tree** -> shows *all calls made*
- **Call Stack** -> shows only the calls *active right now* (one path of the Tree)

## Complexity
- **Time** -> (Number of Calls) x (Work per Call), if work is same in every call
- **Space** -> (Maximum Depth) x (Memory per Frame)

| Shape | Time | Space |
|---|---|---|
| `f(n-1)` once | $O(n)$ | $O(n)$ |
| `f(n/2)` once | $O(\log n)$ | $O(\log n)$ |
| `f(n-1)` twice | $O(2^n)$ | $O(n)$ |

- Above assumes $O(1)$ work per call

## Common Mistakes
- **No Base Case** -> never stops
- **No Progress** -> `f(n)` calls `f(n)` again
- **Skipping past the Base Case** -> `if n == 0` with `f(n - 2)` and odd `n`
- **Stack Overflow** -> too many active calls, can happen even with a *correct* Base Case

## Recursion vs Loops
| | Recursion | Loop |
|---|---|---|
| Repeats by | calling itself | running a block again |
| Stops by | Base Case | condition / `break` |
| Extra Memory | Stack Frames | usually $O(1)$ |
| Suits | nested or branching structure | straight repetition |


## Recursion Problems
| Problem | Base Case | Step | Type |
|---|---|---|---|
| Sum of first n | `n <= 0` -> 0 | `n + f(n-1)` | Functional |
| [[Factorial & Fibonacci\|Factorial]] | `n <= 1` -> 1 | `n * f(n-1)` | Functional |
| [[Arrays\|Sum of Array]] | `i < 0` -> 0 | `a[i] + f(i-1)` | Functional |
| [[Arrays\|Reverse Array]] / [[Strings\|String]] | `l >= r` | swap, `f(l+1, r-1)` | Parameterized |
| [[Palindrome Check\|Palindrome]] | `l >= r` -> true | mismatch -> false, else `f(l+1, r-1)` | Parameterized |
| [[Prime Number Check\|Prime]] | `x*x > n` -> true | divisible -> false, else `f(x+1)` | Parameterized |
| [[Digits & Bases\|Sum of Digits]] | `n == 0` -> 0 | `n % 10 + f(floor(n/10))` | Functional |
| [[Factorial & Fibonacci\|Fibonacci]] | `n <= 1` -> n | `f(n-1) + f(n-2)` | Tree |

- **\*** Sum of Digits needs $n \geq 0$, take `abs(n)` first
- **\*** Recursive Prime goes about $\sqrt{n}$ calls deep
