const secondHighestOccurring = (a: number[]): number => {
	const frequencies = new Map<number, number>();

	for (const val of a) {
		frequencies.set(val, (frequencies.get(val) ?? 0) + 1);
	}

	let highestKey = -1;
	let highestVal = 0;
	let secondKey = -1;
	let secondVal = 0;

	for (const [key, val] of frequencies) {
		if (val > highestVal) {
			[secondKey, secondVal] = [highestKey, highestVal];
			[highestKey, highestVal] = [key, val];
		} else if (val === highestVal) {
			highestKey = Math.min(highestKey, key);
		} else if (val > secondVal || (val === secondVal && key < secondKey)) {
			[secondKey, secondVal] = [key, val];
		}
	}

	return secondKey;
};

const a: number[] = [1, 2, 2, 3, 3, 3];

console.log(secondHighestOccurring(a));

export {};
