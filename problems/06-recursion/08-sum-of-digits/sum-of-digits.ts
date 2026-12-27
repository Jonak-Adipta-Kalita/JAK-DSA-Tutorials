const sumOfDigits = (n: number): number => {
	if (n === 0) return 0;

	return (n % 10) + sumOfDigits(Math.floor(n / 10));
};

const n: number = 5;

console.log(sumOfDigits(Math.abs(n)));

export {};
