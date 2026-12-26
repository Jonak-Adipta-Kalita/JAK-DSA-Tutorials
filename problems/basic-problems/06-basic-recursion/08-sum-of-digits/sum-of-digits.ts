const sum_of_digits = (n: number): number => {
	if (n === 0) return 0;

	return (n % 10) + sum_of_digits(Math.floor(n / 10));
};

const n: number = 5;

console.log(sum_of_digits(Math.abs(n)));

export {};
