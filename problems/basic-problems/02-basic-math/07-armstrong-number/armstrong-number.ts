const is_armstrong = (n: number): boolean => {
	if (n < 0) {
		return false;
	}

	const digits = String(n).length;
	let temp = n;
	let sum = 0;

	while (temp > 0) {
		sum += (temp % 10) ** digits;
		temp = Math.floor(temp / 10);
	}

	return sum === n;
};

const n: number = 5;

console.log(is_armstrong(n));

export {};
