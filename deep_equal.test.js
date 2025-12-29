function deepEqual(val1, val2) {
    if (typeof val1 === "number" && typeof val2 === "number" && isNaN(val1) && isNaN(val2)) {
        return true;
    }

    if (val1 === val2) {
        console.log("1. val1 === val2", val1, val2, val1 === val2);
        return true;
    }

    if (typeof val1 !== typeof val2) {
        console.log("2. typeof val1 !== typeof val2", typeof val1, typeof val2);
        return false;
    }

    if (val1 === null || val2 === null) {
        console.log("3. val1 === null || val2 === null", val1, val2, val1 === val2);
        return val1 === val2;
    }

    if (Array.isArray(val1) || Array.isArray(val2)) {
        if (val1.length !== val2.length) {
            console.log("val1.length !== val2.length", val1.length, val2.length);
            return false;
        }

        for (let i = 0; i < val1.length; i++) {
            console.log(`array deepEqual(val1[${i}], val2[${i}])`, val1[i], val2[i]);
            if (!deepEqual(val1[i], val2[i])) {
                return false;
            }
        }

        return true;
    }

    if (typeof val1 === "object" && typeof val2 === "object") {
        console.log('4. typeof val1 === "object" && typeof val2 === "object"', val1, val2);

        for (const key in val1) {
            console.log(key);
            console.log(`5. deepEqual(val1[key], val2[key])`, val1[key], val2[key]);
            if (deepEqual(val1[key], val2[key])) {
                continue;
            } else {
                return false;
            }
        }

        return true;
    }

    return false;
}

describe("deepEqual", () => {
    // Primitive values
    test("should return true for identical numbers", () => {
        expect(deepEqual(1, 1)).toBe(true);
    });

    test("should return false for different numbers", () => {
        expect(deepEqual(1, 2)).toBe(false);
    });

    test("should return true for identical strings", () => {
        expect(deepEqual("a", "a")).toBe(true);
    });

    test("should return false for different strings", () => {
        expect(deepEqual("a", "b")).toBe(false);
    });

    test("should return true for identical booleans", () => {
        expect(deepEqual(true, true)).toBe(true);
    });

    test("should return false for different booleans", () => {
        expect(deepEqual(true, false)).toBe(false);
    });

    test("should return false for null vs undefined", () => {
        expect(deepEqual(null, undefined)).toBe(false);
    });

    test("should return true for undefined vs undefined", () => {
        expect(deepEqual(undefined, undefined)).toBe(true);
    });

    test("should return true for NaN vs NaN", () => {
        expect(deepEqual(NaN, NaN)).toBe(true);
    });

    test("should return true for +0 vs -0", () => {
        expect(deepEqual(+0, -0)).toBe(true);
    });

    // Arrays
    test("should return true for identical arrays", () => {
        expect(deepEqual([1, 2, 3], [1, 2, 3])).toBe(true);
    });

    test("should return false for different arrays", () => {
        expect(deepEqual([1, 2, 4], [1, 2, 3])).toBe(false);
    });

    test("should return true for arrays with identical nested objects", () => {
        expect(deepEqual([1, { z: 3 }], [1, { z: 3 }])).toBe(true);
    });

    test("should return false for arrays with different nested objects", () => {
        expect(deepEqual([1, { z: 3 }], [1, { z: 4 }])).toBe(false);
    });

    // Objects
    test("should return true for identical objects", () => {
        expect(deepEqual({ x: 1 }, { x: 1 })).toBe(true);
    });

    test("should return true for objects with same properties in different order", () => {
        expect(deepEqual({ x: 1, y: 2 }, { y: 2, x: 1 })).toBe(true);
    });

    test("should return false for objects with different property values", () => {
        expect(deepEqual({ x: 1, y: 2 }, { y: 3, x: 1 })).toBe(false);
    });

    test("should return true for objects with identical nested objects", () => {
        expect(deepEqual({ x: 1, y: { a: 2, b: 3 } }, { y: { a: 2, b: 3 }, x: 1 })).toBe(true);
    });

    test("should return false for objects with different nested objects", () => {
        expect(deepEqual({ x: 1, y: { a: 2, b: 1 } }, { y: { a: 2, b: 3 }, x: 1 })).toBe(false);
    });

    // Mixed types
    test("should return false for array vs object", () => {
        expect(deepEqual([], {})).toBe(false);
    });

    test("should return false for different types", () => {
        expect(deepEqual(1, "1")).toBe(false);
    });

    test("should return true for null vs null", () => {
        expect(deepEqual(null, null)).toBe(true);
    });

    // Functions
    test("should return true for same function reference", () => {
        const f = () => {};
        expect(deepEqual(f, f)).toBe(true);
    });

    test("should return false for different functions", () => {
        expect(
            deepEqual(
                () => {},
                () => {},
            ),
        ).toBe(false);
    });
});
