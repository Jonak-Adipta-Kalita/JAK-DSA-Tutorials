const is_prime = (n: number): boolean => {
	if (n < 2) return false;

	for (let i = 2; i <= n / i; i++) {
		if (n % i === 0) return false;
	}

	return true;
};

const n: number = 5;

console.log(is_prime(n));

export {};
