const is_sorted = (a: number[]): boolean => {
	for (let i = 0; i < a.length - 1; i++) {
		if (a[i] > a[i + 1]) {
			return false;
		}
	}

	return true;
};

const a: number[] = [1, 2, 2, 3, 3, 3];

console.log(is_sorted(a));

export {};
