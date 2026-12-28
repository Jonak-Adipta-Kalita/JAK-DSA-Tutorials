const isIsomorphic = (s: string, t: string): boolean => {
	if (s.length !== t.length) return false;

	const sToT = new Map<string, string>();
	const tToS = new Map<string, string>();

	for (let i = 0; i < s.length; i++) {
		const source = s[i];
		const target = t[i];

		if (sToT.has(source) && sToT.get(source) !== target) {
			return false;
		}

		if (tToS.has(target) && tToS.get(target) !== source) {
			return false;
		}

		sToT.set(source, target);
		tToS.set(target, source);
	}

	return true;
};

const s: string = "abcde";
const t: string = "cdeab";

console.log(isIsomorphic(s, t));

export {};
