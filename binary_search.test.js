/**
 * Binary Search Implementation (Node.js + Jest)
 *
 * Problem:
 * Given a sorted array of integers (non-decreasing order) and a target value,
 * return the index of the target, or -1 if not found.
 *
 * Constraints:
 * - Implement manual binary search.
 * - No built-in binary search utilities.
 * - Time: O(log n)
 * - Space: O(1)
 */

// ---------------------------
// Implementation
// ---------------------------
function binarySearch(nums, target) {
    let left = 0;
    let right = nums.length - 1;

    // l = 0, r = 4
    // [10, 20, 30, 40, 50], 50
    //
    // m = (0 + 4) >> 1 = 2
    // nums[2] > target = 30 > 50
    // else
    // left = 3
    //
    // m = (3 + 4) >> 1 = 3
    // nums[3] > target = 40 > 50
    // else
    // left = 4
    //
    // nums[4] == target = 3 == 3
    //

    while (left <= right) {
        middle = (left + right) >> 1;

        if (nums[middle] == target) {
            return middle;
        }

        if (nums[middle] > target) {
            right = middle - 1;
        } else {
            left = middle + 1;
        }
    }

    return -1;
}

// Export for Jest
module.exports = binarySearch;

// ---------------------------
// Jest Test Cases
// ---------------------------
describe("binarySearch", () => {
    test("target found in middle", () => {
        expect(binarySearch([1, 3, 5, 7, 9], 5)).toBe(2);
    });

    test("target found at start", () => {
        expect(binarySearch([2, 4, 6, 8, 10], 2)).toBe(0);
    });

    test("target found at end", () => {
        expect(binarySearch([10, 20, 30, 40, 50], 50)).toBe(4);
    });

    test("target not found", () => {
        expect(binarySearch([1, 2, 3, 4, 5], 6)).toBe(-1);
    });

    test("single element - found", () => {
        expect(binarySearch([7], 7)).toBe(0);
    });

    test("single element - not found", () => {
        expect(binarySearch([7], 3)).toBe(-1);
    });

    test("empty array", () => {
        expect(binarySearch([], 10)).toBe(-1);
    });

    test("duplicates - any valid index acceptable", () => {
        const nums = [1, 2, 2, 2, 3];
        const res = binarySearch(nums, 2);
        expect([1, 2, 3]).toContain(res);
    });
});
