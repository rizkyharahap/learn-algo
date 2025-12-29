/**
 * Simple Card Game — Return the Winner
 *
 * Problem Description:
 * Two players play a simple card game consisting of N rounds. In each round both players
 * simultaneously play the top card from their sequence (given as arrays of integers).
 * The player with the larger card value wins that round and gets 1 point. If both cards
 * are equal, the round is a draw and no one gets a point. After all rounds are played,
 * the player with the higher total points is the winner.
 *
 * Requirements:
 * - Both players' card sequences have the same length (N >= 1).
 * - Card values are integers (may include duplicates).
 * - Return the result as one of three strings: "Player1", "Player2", or "Draw".
 *
 * Example:
 * p1 = [5, 3, 9]
 * p2 = [2, 7, 9]
 * Rounds:
 *   1) 5 vs 2 -> Player1 wins (P1=1)
 *   2) 3 vs 7 -> Player2 wins (P2=1)
 *   3) 9 vs 9 -> draw
 * Final: P1=1, P2=1 -> "Draw"
 *
 * Task:
 * 1. Implement:
 *        function cardGameWinner(p1, p2) { ... }
 * 2. Explain algorithm and complexity (O(N) time, O(1) space).
 */

// TODO: Implement this function
function cardGameWinner(p1, p2) {
    let scoreP1 = 0;
    let scoreP2 = 0;

    // [1, 2, 3], [4, 2, 1]
    // 1 < 4
    // scoreP2 = 1
    // 2 < 2
    // 3 > 1

    let autoWinScore = (p1.length + 2) >> 1;

    for (let i = 0; i < p1.length; i++) {
        if (scoreP1 == autoWinScore || scoreP2 == autoWinScore) {
            break;
        }

        if (p1[i] > p2[i]) {
            scoreP1++;
        } else if (p1[i] < p2[i]) {
            scoreP2++;
        }
    }

    if (scoreP1 > scoreP2) {
        return "Player1";
    }

    if (scoreP2 > scoreP1) {
        return "Player2";
    }

    return "Draw";
}

module.exports = cardGameWinner;

// ============================
// Jest Test Cases
// ============================

describe("cardGameWinner", () => {
    test("player1 wins more rounds", () => {
        expect(cardGameWinner([5, 3, 9], [2, 1, 4])).toBe("Player1");
    });

    test("player2 wins more rounds", () => {
        expect(cardGameWinner([1, 2, 3], [1, 5, 6])).toBe("Player2");
    });

    test("draw equal rounds", () => {
        expect(cardGameWinner([5, 3, 9], [2, 7, 9])).toBe("Draw");
    });

    test("all rounds draw", () => {
        expect(cardGameWinner([1, 1, 1], [1, 1, 1])).toBe("Draw");
    });

    test("single round p1 wins", () => {
        expect(cardGameWinner([10], [5])).toBe("Player1");
    });

    test("single round p2 wins", () => {
        expect(cardGameWinner([0], [100])).toBe("Player2");
    });

    test("edge cases draw", () => {
        expect(cardGameWinner([5, 3, 9], [2, 7, 9])).toBe("Draw");
    });
});
