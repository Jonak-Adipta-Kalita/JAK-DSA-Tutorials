const isRotationBruteForce = (s: string, t: string): boolean => {
	// Try every rotations of "s"

	if (s.length !== t.length) return false;

	if (s.length === 0 && t.length === 0) return true;

	for (let i = 0; i < s.length; i++) {
		const rotated = s.slice(i) + s.slice(0, i);

		if (rotated === t) return true;
	}

	return false;
};

const isRotationOptimal = (s: string, t: string): boolean => {
	// Do t+t, then check if "s" is a substring of that

	if (s.length !== t.length) return false;

	const joined = t + t;

	return joined.includes(s);
};

const s: string = "abcde";
const t: string = "cdeab";

console.log(isRotationBruteForce(s, t));
console.log(isRotationOptimal(s, t));

export {};
