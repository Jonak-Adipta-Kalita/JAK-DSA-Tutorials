const RUN = 4;

function insertionSort(a: number[], low: number, high: number) {
    for (let i = low + 1; i <= high; i++) {
        const key = a[i];
        let j = i - 1;

        while (j >= low && a[j] > key) {
            a[j + 1] = a[j];
            j--;
        }

        a[j + 1] = key;
    }
}

function merge(left: number[], right: number[]): number[] {
    const res: number[] = [];
    let i = 0;
    let j = 0;

    while (i < left.length && j < right.length) {
        if (left[i] <= right[j]) {
            res.push(left[i]);
            i++;
        } else {
            res.push(right[j]);
            j++;
        }
    }

    return res.concat(left.slice(i), right.slice(j));
}

function timSort(a: number[]) {
    const n = a.length;

    for (let low = 0; low < n; low += RUN) {
        const high = Math.min(low + RUN - 1, n - 1);
        insertionSort(a, low, high);
    }

    for (let size = RUN; size < n; size *= 2) {
        for (let low = 0; low < n; low += 2 * size) {
            const mid = Math.min(low + size, n);
            const end = Math.min(low + 2 * size, n);

            if (mid >= end) {
                continue;
            }

            const merged = merge(a.slice(low, mid), a.slice(mid, end));
            for (let k = 0; k < merged.length; k++) {
                a[low + k] = merged[k];
            }
        }
    }
}

let a = [54, 23, 32, 45, 8, 4, 54, 5];
timSort(a);

console.log("sorted:", a);
