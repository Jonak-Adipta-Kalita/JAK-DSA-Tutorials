const is_perfect = (n: number): boolean => {
	if (n < 2) return false;

	let sum = 1;

	for (let i = 2; i <= n / i; i++) {
		if (n % i === 0) {
			sum += i;

			if (n / i !== i) {
				sum += n / i;
			}
		}
	}

	return sum === n;
};

const n: number = 5;

console.log(is_perfect(n));

export {};
