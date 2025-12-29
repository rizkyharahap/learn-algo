package main

import "testing"

/*
Find Two Numbers That Add to a Target (Two Sum)

Problem Description:
Given an array of integers `nums` and an integer `target`, find two distinct indices
i and j in the array such that nums[i] + nums[j] == target. Return the pair of indices
as a slice of two integers: []int{i, j}. If no such pair exists, return nil.

Requirements:
- Implement an efficient solution (expected O(n) time and O(n) extra space).
- You may assume the input array length is at least 2.
- If multiple valid pairs exist, returning any one valid pair is acceptable.
- Indices must be different (i != j).

Task:
1. Implement:
       func twoSum(nums []int, target int) []int
   which returns two indices or nil.
2. Explain algorithm and complexity (in the comment above).
*/

func twoSum(nums []int, target int) []int {

	// Brute force solution
	// for i := 0; i < len(nums); i++ {
	// 	for j := 0; j < len(nums); j++ {
	// 		if i != j && (nums[i]+nums[j]) == target {
	// 			return []int{i, j}
	// 		}
	// 	}
	// }

	// HashMap Solution
	// nums:   []int{2, 7, 11, 15},
	// target: 9,
	// wantOk: true,
	//
	// m = {}
	// 9 - 2 = 7 => 7 in m ?
	// m = {2:0}
	// 9 - 7 = 2 => 2 in m >
	// return [0, 1]
	m := map[int]int{}

	for i := 0; i < len(nums); i++ {
		if idx, isAny := m[target-nums[i]]; isAny {
			return []int{idx, i}
		}
		m[nums[i]] = i
	}

	return nil
}

func TestTwoSum(t *testing.T) {
	cases := []struct {
		name   string
		nums   []int
		target int
		wantOk bool // whether a valid pair is expected
	}{
		{
			name:   "basic case",
			nums:   []int{2, 7, 11, 15},
			target: 9,
			wantOk: true,
		},
		{
			name:   "negative numbers",
			nums:   []int{-3, 4, 1, 2},
			target: -2,
			wantOk: true,
		},
		{
			name:   "duplicates allowed",
			nums:   []int{5, 5, 3, 10},
			target: 10,
			wantOk: true,
		},
		{
			name:   "no solution",
			nums:   []int{1, 2, 3},
			target: 100,
			wantOk: false,
		},
		{
			name:   "zero and negative mix",
			nums:   []int{0, -1, 2, -3, 1},
			target: -2,
			wantOk: true,
		},
		{
			name:   "large numbers",
			nums:   []int{1000000, 500000, -500000, 123},
			target: 500000,
			wantOk: true,
		},
		{
			name:   "pair at the end",
			nums:   []int{8, 9, 1, 3, 6, 4},
			target: 10,
			wantOk: true,
		},
		{
			name:   "single possible pair (same value used twice but two indices exist)",
			nums:   []int{3, 3},
			target: 6,
			wantOk: true,
		},
		{
			name:   "empty-like but minimal length (should not happen per constraints)",
			nums:   []int{1, 1},
			target: 3,
			wantOk: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := twoSum(tc.nums, tc.target)

			if !tc.wantOk {
				if got != nil {
					t.Fatalf("expected no pair but got %v", got)
				}
				return
			}

			// wantOk == true: validate returned pair
			if got == nil || len(got) != 2 {
				t.Fatalf("expected a valid pair, got %v", got)
			}
			i, j := got[0], got[1]
			// indices must be within bounds and distinct
			if i < 0 || i >= len(tc.nums) || j < 0 || j >= len(tc.nums) {
				t.Fatalf("indices out of range: got %v for nums length %d", got, len(tc.nums))
			}
			if i == j {
				t.Fatalf("indices must be distinct: got %v", got)
			}
			if tc.nums[i]+tc.nums[j] != tc.target {
				t.Fatalf("nums[%d] + nums[%d] = %d; want %d", i, j, tc.nums[i]+tc.nums[j], tc.target)
			}
		})
	}
}

func BenchmarkTwoSum(b *testing.B) {
	// prepare a large input with a guaranteed pair at the end
	n := 100000
	nums := make([]int, n)
	for i := 0; i < n-2; i++ {
		nums[i] = i * 2
	}
	// last two numbers sum to target
	nums[n-2] = 1234567
	nums[n-1] = 7654321
	target := nums[n-2] + nums[n-1]

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		twoSum(nums, target)
	}
}
