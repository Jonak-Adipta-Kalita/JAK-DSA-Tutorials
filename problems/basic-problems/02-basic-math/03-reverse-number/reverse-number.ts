const reverse_number = (n: number): number => {
	let num = Math.abs(n);
	let revNum = 0;

	while (num > 0) {
		revNum = revNum * 10 + (num % 10);
		num = Math.floor(num / 10);
	}

	return n < 0 ? -revNum : revNum;
};

const n: number = 5;

console.log(reverse_number(n));

export {};
