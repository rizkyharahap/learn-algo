/**
 * Word Compression Problem (Jest)
 *
 * Problem Description:
 * A student compresses a word by repeatedly removing groups of 'k' consecutive
 * equal characters. This operation must be performed as long as possible,
 * because removal can cause new adjacent groups of k characters to appear.
 *
 * Example:
 *  word = "abbcccb", k = 3
 *  1) Remove three 'c's: "abbcccb" -> "abbb"
 *  2) Remove three 'b's: "abbb" -> "a"
 *  Final result = "a"
 *
 * Constraints:
 * - 1 <= length of word <= 10^5
 * - 1 <= k <= length of word
 *
 * Task:
 * Implement:
 *   function wordCompressionRecursive(word, k) { ... }
 *
 * The function should return the final compressed string.
 */

// ---------------------------
// Function stub (NO ANSWER)
// ---------------------------
function wordCompressionRecursive(word, k) {
    const stack = [];

    // word = abbcccb, k = 3
    // stack = []
    //
    // loop
    // 0
    // stack = [a:1]
    //
    // 1
    // stack = [a:1, b:1]
    //
    // 2
    // stack = [a:1, b:1, c:1}]
    //
    // 3
    // stack = [a:1, b:1, c:2]

    for (let i = 0; i < word.length; i++) {
        if (stack.length === 0 || stack[stack.length - 1].char != word[i]) {
            stack.push({
                char: word[i],
                count: 1,
            });
        } else {
            stack[stack.length - 1].count++;
        }

        if (stack[stack.length - 1].count === k) {
            stack.pop();
        }
    }

    return stack
        .reduce((a, b) => {
            for (let i = 0; i < b.count; i++) {
                a.push(b.char);
            }

            return a;
        }, [])
        .join("");
}

// ---------------------------
// Jest Test Cases
// ---------------------------
describe("Word Compression - main cases", () => {
    const cases = [
        { name: "example from problem", word: "abbcccb", k: 3, expected: "a" },
        { name: "multiple passes needed", word: "baac", k: 2, expected: "bc" },
        { name: "all characters removed", word: "zzzz", k: 2, expected: "" },
        { name: "no compression possible", word: "abc", k: 2, expected: "abc" },
        { name: "single character", word: "a", k: 1, expected: "" },
        { name: "k=1 - remove all characters", word: "hello", k: 1, expected: "" },
        { name: "k greater than word length", word: "hello", k: 10, expected: "hello" },
        { name: "consecutive groups with different characters", word: "aabbccdd", k: 2, expected: "" },
        { name: "interleaved groups", word: "aaabbbccc", k: 3, expected: "" },
        { name: "multiple groups of same character", word: "aaabbbaaabbb", k: 3, expected: "" },
        { name: "nested removals", word: "abbbaaacccbbb", k: 3, expected: "a" },
        { name: "long string with k=2", word: "aabbccaabbcc", k: 2, expected: "" },
        { name: "no groups of exactly k", word: "aaab", k: 2, expected: "ab" },
        { name: "groups at beginning and end", word: "aabbccaa", k: 2, expected: "" },
        { name: "alternating characters", word: "ababab", k: 3, expected: "ababab" },
        { name: "large k", word: "aaabbbcccdddeee", k: 5, expected: "aaabbbcccdddeee" },
        { name: "complex nested removal", word: "deeeeedebbbbbbcccccc", k: 3, expected: "deede" },
        { name: "consecutive groups that reappear after removal", word: "aaabbbdddcccbbbaaa", k: 3, expected: "" },
    ];

    for (const tc of cases) {
        test(tc.name, () => {
            expect(wordCompressionRecursive(tc.word, tc.k)).toBe(tc.expected);
        });
    }
});

describe("Word Compression - edge cases", () => {
    const cases = [
        { name: "empty string", word: "", k: 2, expected: "" },
        { name: "single group of exactly k", word: "aaa", k: 3, expected: "" },
        { name: "single group of less than k", word: "aa", k: 3, expected: "aa" },
        { name: "multiple non-overlapping groups", word: "aabbcc", k: 2, expected: "" },
        { name: "groups separated by single characters", word: "aaabaaacaaa", k: 3, expected: "bc" },
        { name: "complex case with multiple passes", word: "abbcccbb", k: 3, expected: "ab" },
        { name: "very long string with repeated pattern", word: "aabbccaabbccaabbcc", k: 2, expected: "" },
        { name: "non-overlapping groups of different characters", word: "aaabbbcccdddeeefffggg", k: 3, expected: "" },
        { name: "groups that become adjacent after removal", word: "abbbaaaccc", k: 3, expected: "a" },
    ];

    for (const tc of cases) {
        test(tc.name, () => {
            expect(wordCompressionRecursive(tc.word, tc.k)).toBe(tc.expected);
        });
    }
});
