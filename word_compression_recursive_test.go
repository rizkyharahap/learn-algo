package main

import (
	"fmt"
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
func wordCompressionRecursive(word string, k int) string {
	start := 0
	end := 0
	temp := []string{}

	fmt.Printf("word = %s \n", word)
	for i, c := range word {
		if rune(word[start]) != c {
			start = i
		}

		end = i
		fmt.Printf("temp = %v, start = %d, end = %d, k = %d \n", temp, start, end, k)

		if (end - start) == k-1 {
			temp = append(temp[:start], temp[end:]...)
			result := strings.Join(temp, "") + word[end+1:]
			fmt.Printf("temp = %s, result = %s, word[end:] = %v \n", temp, result, end)
			return wordCompressionRecursive(result, k)
		} else {
			temp = append(temp, string(c))
		}
	}

	result := strings.Join(temp, "")
	return result
}

func TestWordCompressionRecursive(t *testing.T) {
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
			got := wordCompressionRecursive(tt.word, tt.k)
			if got != tt.expected {
				t.Errorf("wordCompressionRecursive(%q, %d) = %q; want %q", tt.word, tt.k, got, tt.expected)
			}
		})
	}
}

func TestWordCompressionRecursiveEdgeCases(t *testing.T) {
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
			got := wordCompressionRecursive(tt.word, tt.k)
			if got != tt.expected {
				t.Errorf("wordCompressionRecursive(%q, %d) = %q; want %q", tt.word, tt.k, got, tt.expected)
			}
		})
	}
}

// Benchmark test to measure performance
func BenchmarkWordCompressionRecursive(b *testing.B) {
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
				wordCompressionRecursive(tc.word, tc.k)
			}
		})
	}
}
