const lcm = (a: number, b: number): number => {
	if (a === 0 || b === 0) return 0;

	let x = Math.abs(a);
	let y = Math.abs(b);

	while (x > 0 && y > 0) {
		if (x > y) x %= y;
		else y %= x;
	}

	const gcd = x === 0 ? y : x;

	return (Math.abs(a) / gcd) * Math.abs(b);
};

const a: number = 12;
const b: number = 18;

console.log(lcm(a, b));

export {};
