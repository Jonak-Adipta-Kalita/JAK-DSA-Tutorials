const reverseString = (s: string): string => {
    const chars = [...s];

    let left = 0;
    let right = s.length - 1;

    [chars[left], chars[right]] = [chars[right], chars[left]];

    return chars.join("");
};

const s: string = "hello";

console.log(reverseString(s));

export {};
