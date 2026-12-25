const largest_digit = (n: number): number => {
	n = Math.abs(n);
	let largest = 0;

	while (n > 0) {
		largest = Math.max(largest, n % 10);
		n = Math.floor(n / 10);
	}

	return largest;
};

const n: number = 5;

console.log(largest_digit(n));

export {};
