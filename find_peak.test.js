/**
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
nums = [1, 3, 5, 4, 2]
The peak is 5.

Task:
1. Implement the function:
       function findPeak(nums) {}
2. Explain the algorithm, time complexity, and space complexity.
*/

function findPeak(nums) {
    let left = 0;
    let right = nums.length - 1;

    // [1, 2, 4, 6, 5, 4, 3, 2, 1]
    // left = 0
    // right = 8
    // mid = 0
    //
    // loop
    // mid = (0 + 8) >> 1 = 4
    // nums[4] < nums[5] = 5 < 4
    // else
    // right = 4
    //
    // mid = (0 + 4) >> 1 = 2
    // nums[2] < nums[3] = 4 < 6
    // left = 3
    //
    // mid = (3 + 4) >> 1 = 3
    // nums[3] < nums[4] = 6 < 5
    // else
    // right = 3
    //
    // nums[3] > nums[4] && nums[3] > nums[2] = 6 > 4 && 6 > 5
    //
    // done

    while (left <= right) {
        let mid = (left + right) >> 1;

        if (nums[mid] < nums[mid + 1]) {
            left = mid + 1;
        } else {
            right = mid;
        }

        if (nums[mid] > nums[mid + 1] && nums[mid] > nums[mid - 1]) {
            return nums[mid];
        }
    }

    return -1;
}

describe("findPeak", () => {
    test("peak", () => {
        const nums = [1, 2, 4, 6, 5, 4, 3, 2, 1];
        expect(findPeak(nums)).toBe(6);
    });

    test("simple peak", () => {
        const nums = [1, 3, 5, 4, 2];
        expect(findPeak(nums)).toBe(5);
    });

    test("peak in the middle", () => {
        const nums = [10, 20, 30, 25, 15];
        expect(findPeak(nums)).toBe(30);
    });

    test("strict increasing then decreasing", () => {
        const nums = [2, 4, 6, 8, 7, 5, 3];
        expect(findPeak(nums)).toBe(8);
    });

    test("valid mountain shape", () => {
        const nums = [1, 5, 9, 7, 3];
        expect(findPeak(nums)).toBe(9);
    });

    test("large peak case", () => {
        const nums = [3, 8, 12, 15, 14, 7, 1];
        expect(findPeak(nums)).toBe(15);
    });
});
