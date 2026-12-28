const largestOddNumber = (s: string): string => {
    let i = 0;
    let j = s.length - 1;

    for (; j >= 0; j--) {
        if (parseInt(s[j]) % 2 != 0) break;
    }

    for (; i <= j; i++) {
        if (s[i] != "0") break;
    }

    return s.slice(i, j - i + 1);
};

const s: string = "123141256433288";

console.log(largestOddNumber(s));

export {};
