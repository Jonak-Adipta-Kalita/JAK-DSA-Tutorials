let a = [54, 23, 32, 45, 8, 4, 54, 5];

const merge = (left: number[], right: number[]): number[] => {
    let res = [];
    let [i, j] = [0, 0];

    while (i < left.length && j < right.length) {
        if (left[i] <= right[j]) {
            res.push(left[i]);
            i++;
        } else {
            res.push(right[j]);
            j++;
        }
    }

    res.push(...left.slice(i));
    res.push(...right.slice(j));

    return res;
};

const merge_sort = (a: number[]): number[] => {
    if (a.length <= 1) {
        return a;
    }

    const mid_index = Math.floor(a.length / 2);

    const left = merge_sort(a.slice(0, mid_index));
    const right = merge_sort(a.slice(mid_index));

    return merge(left, right);
};

console.log("sorted", merge_sort(a));
