const is_palindrome = (n: number): boolean => {
	if (n < 0) {
		return false;
	}

	const original = n;
	let revNum = 0;

	while (n > 0) {
		revNum = revNum * 10 + (n % 10);
		n = Math.floor(n / 10);
	}

	return revNum === original;
};

const n: number = 5;

console.log(is_palindrome(n));

export {};
