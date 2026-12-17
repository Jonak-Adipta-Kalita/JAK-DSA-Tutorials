const partition = (a: number[], low: number, high: number): number => {
    let pivot = a[high];
    let i = low - 1;

    for (let j = low; j < high; j++) {
        if (a[j] < pivot) {
            i++;
            [a[i], a[j]] = [a[j], a[i]];
        }
    }

    [a[i + 1], a[high]] = [a[high], a[i + 1]];

    return i + 1;
};

const quick_sort = (a: number[], low: number, high: number) => {
    if (low >= high) {
        return;
    }

    const i = partition(a, low, high);

    quick_sort(a, low, i - 1);
    quick_sort(a, i + 1, high);
};

let a = [54, 23, 32, 45, 8, 4, 54, 5];
quick_sort(a, 0, a.length - 1);

console.log("sorted", a);
