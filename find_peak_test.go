package main

import (
	"fmt"
	"testing"
)

/*
Given an array of values with exactly 1 peak, find the peak.

Problem Description:
You are given an array of integers that contains exactly one peak.
A "peak" is defined as an element that is strictly greater than its
immediate neighbors (left and right).

Requirements:
- The array always contains exactly one peak.
- The peak is NOT necessarily the maximum element in the array.
- The solution should run efficiently (preferably O(log n) using binary search).
- The array length is at least 3.
- The peak is never at index 0 or the last index.

Example:
nums = []int{1, 3, 5, 4, 2}
The peak is 5.

Task:
1. Implement the function:
       func findPeak(nums []int) int
2. Explain the algorithm, time complexity, and space complexity.
*/

func findPeak(nums []int) int {
	var mid int
	low := 0
	high := len(nums)

	/**
	 * {1, 2, 4, 6, 5, 4, 3, 2, 1}
	 *
	 * m = 4, l = 0, h = 9
	 * 5 < 4, 5 < 6 => h = 3
	 *
	 * m = 1
	 * m = 2 = 4
	 * l = 3 h = 4
	 * m = 3
	 * l = 3 h = 3
	 *
	 */

	for low <= high {
		mid = (low + high) / 2
		fmt.Printf("mid = %d, low = %d, high = %d \n", mid, low, high)

		if nums[mid] < nums[mid+1] {
			low = mid + 1
		} else {
			high = mid
		}

		if nums[mid] > nums[mid+1] && nums[mid] > nums[mid-1] {
			return nums[mid]
		}
	}

	return -1
}

func TestFindPeak(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		expected int
	}{
		{
			name:     "peak",
			nums:     []int{1, 2, 4, 6, 5, 4, 3, 2, 1},
			expected: 6,
		},
		{
			name:     "simple peak",
			nums:     []int{1, 3, 5, 4, 2},
			expected: 5,
		},
		{
			name:     "peak in the middle",
			nums:     []int{10, 20, 30, 25, 15},
			expected: 30,
		},
		{
			name:     "strict increasing then decreasing",
			nums:     []int{2, 4, 6, 8, 7, 5, 3},
			expected: 8,
		},
		{
			name:     "peak with plateau around it not allowed, but valid shape",
			nums:     []int{1, 5, 9, 7, 3},
			expected: 9,
		},
		{
			name:     "large peak case",
			nums:     []int{3, 8, 12, 15, 14, 7, 1},
			expected: 15,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findPeak(tt.nums)
			if got != tt.expected {
				t.Errorf("findPeak(%v) = %v; want %v", tt.nums, got, tt.expected)
			}
		})
	}
}

func BenchmarkFindPeak(b *testing.B) {
	nums := []int{1, 3, 7, 12, 18, 25, 24, 10, 2}

	for i := 0; i < b.N; i++ {
		findPeak(nums)
	}
}
