# Sorting Overview
| Sort | Best | Average | Worst | Space | Stable | One line |
|---|---|---|---|---|---|---|
| [[Bubble Sort]] | $n$ (early exit) | $n^2$ | $n^2$ | $1$ | Yes | swap neighbours, max goes to the end |
| [[Selection Sort]] | $n^2$ | $n^2$ | $n^2$ | $1$ | No | pick the min, put it in front |
| [[Insertion Sort]] | $n$ | $n^2$ | $n^2$ | $1$ | Yes | insert into the sorted left part |
| [[Merge Sort]] | $n\log n$ | $n\log n$ | $n\log n$ | $n$ | Yes | split, sort, merge |
| [[Quick Sort]] | $n\log n$ | $n\log n$ | $n^2$ | $\log n$ avg | No | partition around a pivot |
| [[Tim Sort]] | $n$ | $n\log n$ | $n\log n$ | $n$ | Yes | runs + insertion + merge |

## Which one?
- Small or nearly sorted -> Insertion
- Need guaranteed $n \log n$ and stability -> Merge
- In place and usually fast -> Quick
- Real code -> the built-in sort, see [[C++]], [[Python]], [[Go]], [[TypeScript]]
