const reverse_array = (a: number[], left: number = 0, right: number = a.length - 1): number[] => {
	if (left >= right) return a;

	[a[left], a[right]] = [a[right], a[left]];

	return reverse_array(a, left + 1, right - 1);
};

const a: number[] = [1, 2, 2, 3, 3, 3];

console.log(reverse_array(a));

export {};
