const isPrime = (n: number, x: number = 2): boolean => {
	if (n <= 1) return false;

	if (x * x > n) return true;

	if (n % x === 0) return false;

	return isPrime(n, x + 1);
};

const n: number = 5;

console.log(isPrime(n));

export {};
