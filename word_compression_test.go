package main

import (
	"strings"
	"testing"
)

/*
 * Word Compression Problem Description:
 *
 * A student compresses a word by repeatedly removing groups of 'k' consecutive
 * equal characters. This operation must be performed as long as possible,
 * as removal can trigger new adjacent groups of 'k' characters.
 *
 * Example: word = "abbcccb", k = 3
 * 1. Remove three 'c's: "abbcccb" -> "abbb"
 * 2. Remove three 'b's: "abbb" -> "a"
 * The final word is "a".
 *
 * Constraints:
 * - 1 <= length of word <= 10^5
 * - 1 <= k <= length of word
 *
 * @param word: A string of lowercase English letters.
 * @param k: The number of consecutive equal characters required for removal (the threshold).
 * @return string: The final compressed word.
 */
func wordCompression(word string, k int) string {
	type charCount struct {
		char  rune
		count int
	}

	stack := []charCount{}

	// a
	// stack = [{ a, 1 }]
	// b
	// stack = [{ a, 1}, { b, 1}]
	// b
	// stack = [{ a, 1}, { b, 2}]
	// c
	// stack = [{ a, 1}, { b, 2}, { c, 1}]
	// c
	// stack = [{ a, 1}, { b, 2}, { c, 2}]
	// c
	// stack = [{ a, 1}, { b, 2}]
	// b
	// stack = [{ a, 1}]

	for _, c := range word {
		if len(stack) == 0 || stack[len(stack)-1].char != c {
			stack = append(stack, charCount{
				char:  c,
				count: 1,
			})
		} else {
			stack[len(stack)-1].count++
		}

		if stack[len(stack)-1].count == k {
			stack = stack[:len(stack)-1]
		}
	}

	var result strings.Builder
	for _, s := range stack {
		for i := 0; i < s.count; i++ {
			result.WriteRune(s.char)
		}
	}

	return result.String()
}

func TestWordCompression(t *testing.T) {
	tests := []struct {
		name     string
		word     string
		k        int
		expected string
	}{
		{
			name:     "example from problem",
			word:     "abbcccb",
			k:        3,
			expected: "a",
		},
		{
			name:     "multiple passes needed",
			word:     "baac",
			k:        2,
			expected: "bc",
		},
		{
			name:     "all characters removed",
			word:     "zzzz",
			k:        2,
			expected: "",
		},
		{
			name:     "no compression possible",
			word:     "abc",
			k:        2,
			expected: "abc",
		},
		{
			name:     "single character",
			word:     "a",
			k:        1,
			expected: "",
		},
		{
			name:     "k=1 - remove all characters",
			word:     "hello",
			k:        1,
			expected: "",
		},
		{
			name:     "k greater than word length",
			word:     "hello",
			k:        10,
			expected: "hello",
		},
		{
			name:     "consecutive groups with different characters",
			word:     "aabbccdd",
			k:        2,
			expected: "",
		},
		{
			name:     "interleaved groups",
			word:     "aaabbbccc",
			k:        3,
			expected: "",
		},
		{
			name:     "multiple groups of same character",
			word:     "aaabbbaaabbb",
			k:        3,
			expected: "",
		},
		{
			name:     "nested removals",
			word:     "abbbaaacccbbb",
			k:        3,
			expected: "a",
		},
		{
			name:     "long string with k=2",
			word:     "aabbccaabbcc",
			k:        2,
			expected: "",
		},
		{
			name:     "no groups of exactly k",
			word:     "aaab",
			k:        2,
			expected: "ab",
		},
		{
			name:     "groups at beginning and end",
			word:     "aabbccaa",
			k:        2,
			expected: "",
		},
		{
			name:     "alternating characters",
			word:     "ababab",
			k:        3,
			expected: "ababab",
		},
		{
			name:     "large k",
			word:     "aaabbbcccdddeee",
			k:        5,
			expected: "aaabbbcccdddeee",
		},
		{
			name:     "complex nested removal",
			word:     "deeeeedebbbbbbcccccc",
			k:        3,
			expected: "deede",
		},
		{
			name:     "consecutive groups that reappear after removal",
			word:     "aaabbbdddcccbbbaaa",
			k:        3,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wordCompression(tt.word, tt.k)
			if got != tt.expected {
				t.Errorf("wordCompression(%q, %d) = %q; want %q", tt.word, tt.k, got, tt.expected)
			}
		})
	}
}

func TestWordCompressionEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		word     string
		k        int
		expected string
	}{
		{
			name:     "empty string",
			word:     "",
			k:        2,
			expected: "",
		},
		{
			name:     "single group of exactly k",
			word:     "aaa",
			k:        3,
			expected: "",
		},
		{
			name:     "single group of less than k",
			word:     "aa",
			k:        3,
			expected: "aa",
		},
		{
			name:     "multiple non-overlapping groups",
			word:     "aabbcc",
			k:        2,
			expected: "",
		},
		{
			name:     "groups separated by single characters",
			word:     "aaabaaacaaa",
			k:        3,
			expected: "bc",
		},
		{
			name:     "complex case with multiple passes",
			word:     "abbcccbb",
			k:        3,
			expected: "ab",
		},
		{
			name:     "very long string with repeated pattern",
			word:     "aabbccaabbccaabbcc",
			k:        2,
			expected: "",
		},
		{
			name:     "non-overlapping groups of different characters",
			word:     "aaabbbcccdddeeefffggg",
			k:        3,
			expected: "",
		},
		{
			name:     "groups that become adjacent after removal",
			word:     "abbbaaaccc",
			k:        3,
			expected: "a",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wordCompression(tt.word, tt.k)
			if got != tt.expected {
				t.Errorf("wordCompression(%q, %d) = %q; want %q", tt.word, tt.k, got, tt.expected)
			}
		})
	}
}

// Benchmark test to measure performance
func BenchmarkWordCompression(b *testing.B) {
	testCases := []struct {
		name string
		word string
		k    int
	}{
		{
			name: "basic case",
			word: "abbcccb",
			k:    3,
		},
		{
			name: "long string with groups",
			word: "aabbccaabbccaabbccaabbccaabbcc",
			k:    2,
		},
		{
			name: "complex case",
			word: "deeeeedebbbbbbcccccc",
			k:    3,
		},
		{
			name: "very long string",
			word: "aaa" + "bbb" + "ccc" + "aaa" + "bbb" + "ccc" + "aaa" + "bbb" + "ccc" + "aaa" + "bbb" + "ccc" + "aaa" + "bbb" + "ccc",
			k:    3,
		},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				wordCompression(tc.word, tc.k)
			}
		})
	}
}
