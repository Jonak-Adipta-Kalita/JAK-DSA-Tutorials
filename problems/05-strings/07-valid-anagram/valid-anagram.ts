const isAnagramBruteForce = (s: string, t: string): boolean => {
	// Sort s & t and check if they are equal

	if (s.length !== t.length) return false;

	return [...s].sort().join("") === [...t].sort().join("");
};

const isAnagramOptimal = (s: string, t: string): boolean => {
	// Add the frequencies of chars in "s" and then subtract that of "t", and check if any frequency is non-zero

	if (s.length !== t.length) return false;

	const frequencies = new Map<string, number>();

	for (const it of s) {
		frequencies.set(it, (frequencies.get(it) ?? 0) + 1);
	}

	for (const it of t) {
		frequencies.set(it, (frequencies.get(it) ?? 0) - 1);
	}

	for (const it of frequencies.values()) {
		if (it !== 0) return false;
	}

	return true;
};

const s: string = "abcde";
const t: string = "cdeab";

console.log(isAnagramBruteForce(s, t));
console.log(isAnagramOptimal(s, t));

export {};
