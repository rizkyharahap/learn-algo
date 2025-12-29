/**
 * ===============================
 * Two Sum — Find Two Numbers That Add Up to a Target
 * ===============================
 *
 * Problem Description:
 * Given an array of integers `nums` and an integer `target`, find two distinct
 * indices i and j such that:
 *
 *      nums[i] + nums[j] === target
 *
 * Return the pair of indices as [i, j]. If no pair exists, return null.
 *
 * Requirements:
 * - Array length >= 2.
 * - Integers may be positive, negative, or zero.
 * - If multiple valid solutions exist, returning any one of them is fine.
 * - Indices must be distinct (i !== j).
 * - Expected time complexity: O(n)
 * - Expected extra space: O(n)
 * - Use a hash map to track seen values.
 *
 * Task:
 * 1. Implement:
 *        function twoSum(nums, target)
 * 2. Follow O(n) hash map strategy.
 */

// =========================
// Implementation
// =========================

function twoSum(nums, target) {
    // bruteforce
    // for (let i = 0; i < nums.length; i++) {
    //     for (let j = 0; j < nums.length; j++) {
    //         if (i == j) continue;

    //         if (nums[i] + nums[j] === target) {
    //             return [i, j];
    //         }
    //     }
    // }

    founded = new Map();

    // founded = {}
    //
    // [2, 7, 11, 15], 9
    //
    // loop
    // 0
    // founded = {2=0}
    //
    // 1
    //

    for (let i = 0; i < nums.length; i++) {
        let need = target - nums[i];

        if (founded.size === 0 || founded.get(need) === undefined) {
            founded.set(nums[i], i);
        } else {
            return [founded.get(need), i];
        }
    }

    return null;
}

// =========================
// Test Cases (Jest)
// =========================

describe("Two Sum Tests", () => {
    test("basic case", () => {
        expect(twoSum([2, 7, 11, 15], 9)).toEqual([0, 1]);
    });

    test("negative numbers", () => {
        const result = twoSum([-3, 4, 1, 2], -2);
        expect(result).not.toBeNull();
        expect([-3 + numsAt(result, [-3, 4, 1, 2])]).toBeTruthy;
    });

    test("duplicates allowed", () => {
        const res = twoSum([5, 5, 3, 10], 10);
        expect(res).not.toBeNull();
        expect(res.length).toBe(2);
    });

    test("no solution", () => {
        expect(twoSum([1, 2, 3], 100)).toBeNull();
    });

    test("zero and negative mix", () => {
        const res = twoSum([0, -1, 2, -3, 1], -2);
        expect(res).not.toBeNull();
    });

    test("large numbers", () => {
        const res = twoSum([1000000, 500000, -500000, 123], 500000);
        expect(res).not.toBeNull();
    });

    test("pair at the end", () => {
        const res = twoSum([8, 9, 1, 3, 6, 4], 10);
        expect(res).not.toBeNull();
    });

    test("same value used twice (indices distinct)", () => {
        const res = twoSum([3, 3], 6);
        expect(res).toEqual([0, 1]);
    });
});

// helper to check sum correctness
function numsAt(pair, arr) {
    return arr[pair[0]] + arr[pair[1]];
}

module.exports = twoSum;
