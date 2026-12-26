const is_palindrome = (s: string, left: number = 0, right: number = s.length - 1): boolean => {
	if (left >= right) return true;

	if (s[left] !== s[right]) return false;

	return is_palindrome(s, left + 1, right - 1);
};

const s: string = "hello";

console.log(is_palindrome(s));

export {};
