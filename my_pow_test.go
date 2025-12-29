package main

import (
	"testing"
)

/*
Implement an exponent function without using any built-in math library.

Problem Description:
You must compute x^n (x raised to the power n) using your own implementation.

Requirements:
- Do NOT use math.Pow or any prebuilt power/exponent function.
- Handle positive exponents, zero exponent, and negative exponents.
- Your implementation should be efficient (preferably using fast exponentiation).
- After implementing the function, analyze the time and space complexity.

Example:
x = 2, n = 10  ->  1024
x = 5, n = -2  ->  0.04

Task:
1. Implement the function:
       func myPow(x float64, n int) float64
2. Explain the algorithm, time complexity, and space complexity.
*/

func myPow(x float64, n int) float64 {

	if n == 0 {
		return 1
	}

	// n even => (x * x) ^ n/2
	// n odd => x * x * x ^ (n - 1)
	//
	// x = 2, n = 10
	//
	// power = 10
	// result = 1.0
	//
	// loop
	// mod power 10 = 0
	// x = 4
	// power = 5
	//
	// mod power 5 = 1
	// result = 1.0 * 4 = 4
	// x = 16
	// power = 2
	//
	// mod power 2 = 0
	// x = 256
	// power = 1
	//
	// mod power 1 = 1
	// result = 4 * 256 = 1024
	// x = 65636
	// power = 0

	power := n
	if power < 0 {
		power = -power
	}

	result := 1.0

	for power > 0 {
		if power%2 == 1 {
			result *= x
		}

		x *= x

		power /= 2
	}

	if n < 0 {
		return 1 / result
	}

	return result
}

func TestMyPow(t *testing.T) {
	tests := []struct {
		name     string
		x        float64
		n        int
		expected float64
	}{
		{
			name:     "positive exponent",
			x:        2,
			n:        10,
			expected: 1024,
		},
		{
			name:     "zero exponent",
			x:        5,
			n:        0,
			expected: 1,
		},
		{
			name:     "negative exponent",
			x:        5,
			n:        -2,
			expected: 0.04,
		},
		{
			name:     "fraction base",
			x:        0.5,
			n:        3,
			expected: 0.125,
		},
		{
			name:     "one exponent",
			x:        9,
			n:        1,
			expected: 9,
		},
		{
			name:     "negative base even exponent",
			x:        -2,
			n:        4,
			expected: 16,
		},
		{
			name:     "negative base odd exponent",
			x:        -2,
			n:        3,
			expected: -8,
		},
		{
			name:     "large exponent",
			x:        2,
			n:        30,
			expected: 1073741824,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := myPow(tt.x, tt.n)

			// floating equality: allow small error margin
			if diff := got - tt.expected; diff < -1e-9 || diff > 1e-9 {
				t.Errorf("myPow(%v, %v) = %v; want %v", tt.x, tt.n, got, tt.expected)
			}
		})
	}
}

func BenchmarkMyPow(b *testing.B) {
	for i := 0; i < b.N; i++ {
		myPow(1.0001, 1000000)
	}
}
