const reverseString = (s: string): string => {
    const chars = [...s];

    let left = 0;
    let right = chars.length - 1;

    while (left < right) {
        [chars[left], chars[right]] = [chars[right], chars[left]];
        left++;
        right--;
    }

    return chars.join("");
};

const s: string = "hello";

console.log(reverseString(s));

export {};
