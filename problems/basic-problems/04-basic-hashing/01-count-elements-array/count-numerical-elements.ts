const useHashArray = (arr: number[], queries: number[]): void => {
	// precompute
	const minValue = arr.length > 0 ? Math.min(...arr) : 0;
	const maxValue = arr.length > 0 ? Math.max(...arr) : 0;

	const hashArray: number[] = new Array(maxValue - minValue + 1).fill(0);
	for (const value of arr) {
		hashArray[value - minValue]++;
	}

	for (const value of queries) {
		if (value < minValue || value > maxValue) {
			console.log(0);
		} else {
			console.log(hashArray[value - minValue]);
		}
	}
};

const useHashMap = (arr: number[], queries: number[]): void => {
	// precompute
	const hashMap = new Map<number, number>();
	for (const value of arr) {
		hashMap.set(value, (hashMap.get(value) ?? 0) + 1);
	}

	for (const value of queries) {
		console.log(hashMap.get(value) ?? 0);
	}
};

const arr: number[] = [1, 3, 2, 1, 3, 1];
const queries: number[] = [1, 4, 2, 3, 12];

// useHashArray(arr, queries);
useHashMap(arr, queries);

export {};
