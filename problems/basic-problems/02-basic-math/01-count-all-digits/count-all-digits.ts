const count_all_digits = (n: number): number => {
    n = Math.abs(n);

    if (n === 0) {
        return 1;
    }

    let counter = 0;

    while (n > 0) {
        n = Math.floor(n / 10);
        counter++;
    }

    return counter;
};

const n: number = 5235462;

console.log(count_all_digits(n));

export {};
