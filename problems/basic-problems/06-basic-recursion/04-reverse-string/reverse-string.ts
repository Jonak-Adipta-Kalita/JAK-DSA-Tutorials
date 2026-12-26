const reverse_chars = (chars: string[], left: number, right: number): void => {
	if (left >= right) return;

	[chars[left], chars[right]] = [chars[right], chars[left]];

	reverse_chars(chars, left + 1, right - 1);
};

const reverse_string = (s: string): string => {
	const chars = s.split("");
	reverse_chars(chars, 0, chars.length - 1);
	return chars.join("");
};

const s: string = "hello";

console.log(reverse_string(s));

export {};
