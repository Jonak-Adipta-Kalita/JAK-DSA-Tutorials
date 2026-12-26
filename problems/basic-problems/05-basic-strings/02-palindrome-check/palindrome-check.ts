const is_palindrome = (s: string): boolean => {
	let left = 0;
	let right = s.length - 1;

	while (left < right) {
		if (s[left] !== s[right]) return false;

		left++;
		right--;
	}

	return true;
};

const s: string = "hello";

console.log(is_palindrome(s));

export {};
