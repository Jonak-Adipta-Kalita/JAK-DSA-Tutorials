const longestCommonPrefixBruteForce = (words: string[]): string => {
	if (words.length === 0) return "";

	words.sort();

	const first = words[0];
	const last = words[words.length - 1];

	let length = 0;
	while (length < first.length && length < last.length && first[length] === last[length]) {
		length++;
	}

	return first.slice(0, length);
};

const longestCommonPrefixOptimal = (words: string[]): string => {
	if (words.length === 0) return "";

	const first = words[0];

	for (let i = 0; i < first.length; i++) {
		for (let row = 1; row < words.length; row++) {
			if (i >= words[row].length || words[row][i] !== first[i]) {
				return first.slice(0, i);
			}
		}
	}

	return first;
};

const words: string[] = ["flower", "flow", "flight"];

console.log(longestCommonPrefixBruteForce(words));
console.log(longestCommonPrefixOptimal(words));

export {};
