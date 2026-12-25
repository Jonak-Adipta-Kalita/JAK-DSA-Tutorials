const factorial = (n: number): bigint => {
	let val = 1n;

	for (let i = 2; i <= n; i++) {
		val *= BigInt(i);
	}

	return val;
};

const n: number = 5;

console.log(factorial(n).toString());

export {};
