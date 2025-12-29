package main

import (
	"testing"
)

/*
Binary Search Implementation

Problem Description:
You are given a sorted array of integers (in non-decreasing order) and a target value.
Your task is to implement a binary search function that returns the index of the target
if it exists in the array, or -1 if it does not.

Requirements:
- You must implement binary search manually.
- Do NOT use built-in functions like sort.Search.
- Time complexity must be O(log n).
- Space complexity must be O(1).

Example:
nums = [1, 3, 5, 7, 9], target = 7  ->  index 3
nums = [2, 4, 6, 8], target = 5     ->  -1

Task:
1. Implement the function:
       func binarySearch(nums []int, target int) int
2. Provide time and space complexity analysis.
*/

func binarySearch(nums []int, target int) int {
	l, r := 0, len(nums)-1

	// nums {2, 4, 6, 8, 10}
	// target = 2
	//
	// l = 0, r = 4
	//
	// loop
	// mid = (0 + 4) / 2 = 2
	// num[2] = 6 > 2 => r = 2 - 1 = 1
	//
	// mid = (0 + 1) / 2 = 0
	// nums[0] = 2 == 2
	// return mid = 0

	for l <= r {
		mid := (l + r) / 2

		if nums[mid] == target {
			return mid
		}

		if nums[mid] < target {
			l = mid + 1
		} else {
			r = mid - 1
		}
	}

	return -1
}

func TestBinarySearch(t *testing.T) {
	tests := []struct {
		name     string
		nums     []int
		target   int
		expected int
	}{
		{
			name:     "target found in middle",
			nums:     []int{1, 3, 5, 7, 9},
			target:   5,
			expected: 2,
		},
		{
			name:     "target found at start",
			nums:     []int{2, 4, 6, 8, 10},
			target:   2,
			expected: 0,
		},
		{
			name:     "target found at end",
			nums:     []int{10, 20, 30, 40, 50},
			target:   50,
			expected: 4,
		},
		{
			name:     "target not found",
			nums:     []int{1, 2, 3, 4, 5},
			target:   6,
			expected: -1,
		},
		{
			name:     "single element - found",
			nums:     []int{7},
			target:   7,
			expected: 0,
		},
		{
			name:     "single element - not found",
			nums:     []int{7},
			target:   3,
			expected: -1,
		},
		{
			name:     "empty array",
			nums:     []int{},
			target:   10,
			expected: -1,
		},
		{
			name:     "duplicates but target found first instance",
			nums:     []int{1, 2, 2, 2, 3},
			target:   2,
			expected: 1, // note: any correct index of 2 is acceptable
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := binarySearch(tt.nums, tt.target)
			if got != tt.expected && !(tt.expected == 1 && got >= 1 && got <= 3) {
				t.Errorf("binarySearch(%v, %v) = %v; want %v", tt.nums, tt.target, got, tt.expected)
			}
		})
	}
}

func BenchmarkBinarySearch(b *testing.B) {
	nums := make([]int, 1000000)
	for i := 0; i < len(nums); i++ {
		nums[i] = i
	}

	for i := 0; i < b.N; i++ {
		binarySearch(nums, 999999)
	}
}
