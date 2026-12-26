const is_prime = (n: number, x: number = 2): boolean => {
	if (n <= 1) return false;

	if (x * x > n) return true;

	if (n % x === 0) return false;

	return is_prime(n, x + 1);
};

const n: number = 5;

console.log(is_prime(n));

export {};
