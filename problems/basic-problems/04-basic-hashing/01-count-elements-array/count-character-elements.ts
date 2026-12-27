const useHashArray = (arr: string[], queries: string[]): void => {
	// precompute
	const hashArray: number[] = new Array(256).fill(0);
	for (const ch of arr) {
		hashArray[ch.charCodeAt(0)]++;
	}

	for (const ch of queries) {
		console.log(hashArray[ch.charCodeAt(0)]);
	}
};

const useHashMap = (arr: string[], queries: string[]): void => {
	// precompute
	const hashMap = new Map<string, number>();
	for (const ch of arr) {
		hashMap.set(ch, (hashMap.get(ch) ?? 0) + 1);
	}

	for (const ch of queries) {
		console.log(hashMap.get(ch) ?? 0);
	}
};

const arr: string[] = ["a", "b", "c", "a", "b", "a"];
const queries: string[] = ["a", "b", "c", "z"];

// useHashArray(arr, queries);
useHashMap(arr, queries);

export {};
