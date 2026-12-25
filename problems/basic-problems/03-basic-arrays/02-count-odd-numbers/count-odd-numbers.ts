const count_odd = (a: number[]): number => {
	let count = 0;

	for (const num of a) {
		if (num % 2 !== 0) {
			count++;
		}
	}

	return count;
};

const a: number[] = [1, 2, 2, 3, 3, 3];

console.log(count_odd(a));

export {};
