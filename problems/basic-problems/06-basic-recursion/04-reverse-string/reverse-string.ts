const reverseChars = (chars: string[], left: number, right: number): void => {
	if (left >= right) return;

	[chars[left], chars[right]] = [chars[right], chars[left]];

	reverseChars(chars, left + 1, right - 1);
};

const reverseString = (s: string): string => {
	const chars = s.split("");
	reverseChars(chars, 0, chars.length - 1);
	return chars.join("");
};

const s: string = "hello";

console.log(reverseString(s));

export {};
