const gcd = (a: number, b: number): number => {
	a = Math.abs(a);
	b = Math.abs(b);

	while (a > 0 && b > 0) {
		if (a > b) a %= b;
		else b %= a;
	}

	return a === 0 ? b : a;
};

const a: number = 12;
const b: number = 18;

console.log(gcd(a, b));

export {};
