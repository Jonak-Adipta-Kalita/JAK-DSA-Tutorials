const sumArray = (a: number[], lastIndex: number = a.length - 1): number => {
	if (lastIndex < 0) return 0;

	return a[lastIndex] + sumArray(a, lastIndex - 1);
};

const a: number[] = [1, 2, 2, 3, 3, 3];

console.log(sumArray(a));

export {};
