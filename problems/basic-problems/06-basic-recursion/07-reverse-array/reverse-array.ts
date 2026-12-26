const reverseArray = (a: number[], left: number = 0, right: number = a.length - 1): number[] => {
	if (left >= right) return a;

	[a[left], a[right]] = [a[right], a[left]];

	return reverseArray(a, left + 1, right - 1);
};

const a: number[] = [1, 2, 2, 3, 3, 3];

console.log(reverseArray(a));

export {};
