const sumFirstN = (n: number): number => {
	if (n <= 0) return 0;

	return n + sumFirstN(n - 1);
};

const n: number = 5;

console.log(sumFirstN(n));

export {};
