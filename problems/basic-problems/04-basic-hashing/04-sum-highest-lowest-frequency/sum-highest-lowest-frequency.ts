const sumHighestLowestFrequency = (a: number[]): number => {
	if (a.length === 0) return -1;

	const frequencies = new Map<number, number>();

	for (const val of a) {
		frequencies.set(val, (frequencies.get(val) ?? 0) + 1);
	}

	return Math.max(...frequencies.values()) + Math.min(...frequencies.values());
};

const a: number[] = [1, 2, 2, 3, 3, 3];

console.log(sumHighestLowestFrequency(a));

export {};
