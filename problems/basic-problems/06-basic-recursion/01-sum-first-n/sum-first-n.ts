const sum_first_n = (n: number): number => {
	if (n <= 0) return 0;

	return n + sum_first_n(n - 1);
};

const n: number = 5;

console.log(sum_first_n(n));

export {};
