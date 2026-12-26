// I am only gonna implement the Sieve of Eratosthenes, no reason in implementing the divisor b.s. ;-;

const count_primes = (n: number): number[] => {
	if (n < 2) return [];

	const isPrimeMarked: boolean[] = new Array(n + 1).fill(true)
	isPrimeMarked[0] = false;
	isPrimeMarked[1] = false;

	for (let p = 2; p <= n / p; p++) {
		if (!isPrimeMarked[p]) continue;

		for (let factor = p; factor <= n / p; factor++) {
			isPrimeMarked[p * factor] = false;
		}
	}

	const primes: number[] = []

	for (let i = 2; i <= n; i++) {
		if (isPrimeMarked[i]) {
			primes.push(i)
		}
	}

	return primes
};

const n: number = 55;

console.log(count_primes(n));

export { };
