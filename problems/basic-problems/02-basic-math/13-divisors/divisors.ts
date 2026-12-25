const divisors_withBruteForce = (n: number): number[] => {
    const divisors: number[] = [];

    for (let i = 1; i <= n; i++) {
        if (n % i == 0) {
            divisors.push(i);
        }
    }

    return divisors;
};

const divisors_withSqrt = (n: number): number[] => {
    const divisors: number[] = [];

    for (let i = 1; i <= Math.sqrt(n); i++) {
        if (n % i == 0) {
            divisors.push(i);

            if (n / i != i) {
                divisors.push(n / i);
            }
        }
    }

    divisors.sort((a, b) => a - b);
    return divisors;
};

const n: number = 36;

console.log(divisors_withBruteForce(n));
console.log(divisors_withSqrt(n));

export {};
