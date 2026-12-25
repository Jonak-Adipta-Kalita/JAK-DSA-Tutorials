const sum_array = (a: number[]): number => {
    let sum = 0;

    for (const i of a) {
        sum += i;
    }

    return sum;
};

const a: number[] = [1, 2, 2, 3, 3, 3];

console.log(sum_array(a));

export {};
