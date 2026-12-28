const highestOccurring = (a: number[]): number => {
    const frequencies = new Map<number, number>();

    for (const val of a) {
        frequencies.set(val, (frequencies.get(val) ?? 0) + 1);
    }

    let highestKey = 0;
    let highestVal = 0;

    for (const [key, val] of frequencies) {
        if (val > highestVal || (val === highestVal && key < highestKey)) {
            highestKey = key;
            highestVal = val;
        }
    }

    return highestKey;
};

const a: number[] = [1, 2, 2, 3, 3, 3];

console.log(highestOccurring(a));

export {};
