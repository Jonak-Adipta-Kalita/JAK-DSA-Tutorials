# TypeScript
- How to do the common things. Loops: [[Loops Across Languages]]

## Input
```ts
import { readFileSync } from "fs";
const data = readFileSync(0, "utf8").trim().split(/\s+/).map(Number);
const [n, ...a] = data;
```

## Math
```ts
const q = Math.trunc(17 / 5);   // 3
const r = 17 % 5;               // 2
const p = Math.abs(-13);
const big = 20n * 19n;          // BigInt
```
- `/` gives decimals, so use `Math.floor` or `Math.trunc`
- Integers are exact only up to $2^{53}-1$

## Strings and Characters
```ts
const s = "hello";
const part = s.slice(1, 4);
const rev = [...s].reverse().join("");
const d = Number("7");
const next = String.fromCharCode("A".charCodeAt(0) + 2);
const ok = /[a-z0-9]/i.test(s[0]);
const found = s.includes("ll");
```
- Strings are immutable

## Arrays
```ts
const v = [3, 1, 2];
v.push(4);
[v[0], v[1]] = [v[1], v[0]];
v.reverse();
const hi = Math.max(...v);
const total = v.reduce((sum, x) => sum + x, 0);
```

## Hash Map
```ts
const freq = new Map<number, number>();
for (const x of v) freq.set(x, (freq.get(x) ?? 0) + 1);
if (freq.has(3)) console.log(freq.get(3));
for (const [key, c] of freq) console.log(key, c);
```

## Sorting
```ts
v.sort((x, y) => x - y);
```
- **\*** Plain `v.sort()` sorts as *strings*: `[10, 2]` stays `[10, 2]`
