const count_odd_digits = (n: number): number => {
	n = Math.abs(n);
	let counter = 0;

	while (n > 0) {
		if ((n % 10) % 2 !== 0) {
			counter++;
		}
		n = Math.floor(n / 10);
	}

	return counter;
};

const n: number = 5;

console.log(count_odd_digits(n));

export {};
