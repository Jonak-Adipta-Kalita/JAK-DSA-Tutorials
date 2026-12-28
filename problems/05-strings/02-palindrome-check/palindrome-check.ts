const isPalindromeWord = (s: string): boolean => {
    let left = 0;
    let right = s.length - 1;

    while (left < right) {
        if (s[left] !== s[right]) return false;

        left++;
        right--;
    }

    return true;
};

class LinePalindrome {
    // Only ASCII letters and digits count, and case is ignored
    private isAlphaNumeric(ch: string): boolean {
        return /^[a-zA-Z0-9]$/.test(ch);
    }

    isPalindrome(s: string): boolean {
        const cleaned = [...s]
            .filter((ch) => this.isAlphaNumeric(ch))
            .join("")
            .toLowerCase();

        const reversedString = [...cleaned].reverse().join("");

        return reversedString == cleaned;
    }
}

const word: string = "hello";
const sentence: string = "A man, a plan, a canal: Panama";

console.log(isPalindromeWord(word));
console.log(new LinePalindrome().isPalindrome(sentence));

export {};
