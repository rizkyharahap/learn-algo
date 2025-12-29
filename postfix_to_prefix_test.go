package main

import (
	"strings"
	"testing"
)

/*
Postfix to Prefix Conversion

Problem Description:
Given a valid postfix (Reverse Polish Notation) expression containing operands
(single-letter or multi-digit numbers allowed separated without spaces) and operators
(from the set {+, -, *, /, ^}), convert it to its equivalent prefix expression.

Assumptions / Clarifications:
- The postfix expression tokens are provided as a single string where tokens are space-separated.
  (This simplifies multi-digit numbers and multi-letter operands.)
- Valid tokens: operands (e.g., "a", "12", "var") and operators "+", "-", "*", "/", "^".
- The postfix input is guaranteed to be a valid expression.
- Output prefix expression should be space-separated tokens as well.

Example:
postfix = "a b c * +"
1) b c *  -> * b c
2) a (* b c) -> + a (* b c)
prefix = "+ a * b c"

Task:
1. Implement:
       func postfixToPrefix(postfix string) string
2. Explain algorithm and complexity (O(T) time, O(T) space where T is number of tokens).
*/

func postfixToPrefix(postfix string) string {
	/*
		postfix = "a b c * +"
		prefix = "+ a * b c"

		stack = []
		loop
		a == operand => stack [a]
		b == operand => stack [a,b]
		c == operand => stack [a,b,c]
		* == operator => stack[a,"* b c"]
		- == operator => stack["- a * b c"]
	*/

	/*
		postfix:  "5 6 7 * + 1 -",
		expected: "- + 5 * 6 7 1",

		stack = []
		loop
		5 => stack [5]
		6 => stack [5,6]
		7 => stack [5,6,7]
		* => stack [5, "* 6 7"]
		+ => stack ["+ 5 * 6 7"]
		1 => stack ["+ 5 * 6 7", 1]
		- => stack ["- + 5 * 6 7 1]
	*/

	tokens := strings.Fields(postfix)
	stack := make([]string, 0, len(tokens))

	operators := map[string]struct{}{"+": {}, "-": {}, "*": {}, "/": {}, "^": {}}

	for _, t := range tokens {

		if _, isOp := operators[t]; isOp {
			r := stack[len(stack)-1]
			l := stack[len(stack)-2]

			combined := t + " " + l + " " + r
			stack = append(stack[:len(stack)-2], combined)

		} else {
			stack = append(stack, t)
		}
	}

	return stack[0]
}

func TestPostfixToPrefix(t *testing.T) {
	tests := []struct {
		name     string
		postfix  string
		expected string
	}{
		{
			name:     "simple multiplication and addition",
			postfix:  "a b c * +",
			expected: "+ a * b c",
		},
		{
			name:     "single operator",
			postfix:  "2 3 +",
			expected: "+ 2 3",
		},
		{
			name:     "longer expression",
			postfix:  "5 6 7 * + 1 -",
			expected: "- + 5 * 6 7 1",
		},
		{
			name:     "exponent and multiply",
			postfix:  "a b ^ c d * +",
			expected: "+ ^ a b * c d",
		},
		{
			name:     "multi-digit operands",
			postfix:  "12 3 / 4 5 * +",
			expected: "+ / 12 3 * 4 5",
		},
		{
			name:     "nested operations",
			postfix:  "a b + c d + *",
			expected: "* + a b + c d",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := postfixToPrefix(tt.postfix)
			if got != tt.expected {
				t.Errorf("postfixToPrefix(%q) = %q; want %q", tt.postfix, got, tt.expected)
			}
		})
	}
}

func BenchmarkPostfixToPrefix(b *testing.B) {
	expr := "a b c * + d e f * + g +"
	for i := 0; i < b.N; i++ {
		postfixToPrefix(expr)
	}
}
