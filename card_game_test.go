package main

import (
	"testing"
)

/*
Simple Card Game — Return the Winner

Problem Description:
Two players play a simple card game consisting of N rounds. In each round both players
simultaneously play the top card from their sequence (given as slices of integers).
The player with the larger card value wins that round and gets 1 point. If both cards
are equal, the round is a draw and no one gets a point. After all rounds are played,
the player with the higher total points is the winner.

Requirements:
- Both players' card sequences have the same length (N >= 1).
- Card values are integers (may include duplicates).
- Return the result as one of three strings: "Player1", "Player2", or "Draw".

Example:
p1 = []int{5, 3, 9}
p2 = []int{2, 7, 9}
Rounds:
  1) 5 vs 2 -> Player1 wins (P1=1)
  2) 3 vs 7 -> Player2 wins (P2=1)
  3) 9 vs 9 -> draw
Final: P1=1, P2=1 -> "Draw"

Task:
1. Implement:
       func cardGameWinner(p1, p2 []int) string
2. Explain algorithm and complexity (O(N) time, O(1) space).
*/

func cardGameWinner(p1, p2 []int) string {
	// p1 = {5, 3, 9}
	// p2 = {2, 1, 4}
	//
	// loop 0
	// 5 > 2 => p1 = 1, p2 = 0
	// 3 > 1 => p1 = 2, p2 = 0
	//
	// p1 > p1.len / 2 = 2 > 1 => return p1

	countP1, countP2 := 0, 0
	limit := len(p1) / 2

	for i := 0; i < len(p1); i++ {
		if p1[i] > p2[i] {
			countP1++
		} else if p1[i] < p2[i] {
			countP2++
		} else {
			limit--
		}

		if countP1 > limit || countP2 > limit {
			break
		}
	}

	if countP1 > countP2 {
		return "Player1"
	}

	if countP1 < countP2 {
		return "Player2"
	}

	return "Draw"
}

func TestCardGameWinner(t *testing.T) {
	tests := []struct {
		name     string
		p1       []int
		p2       []int
		expected string
	}{
		{
			name:     "player1 wins more rounds",
			p1:       []int{5, 3, 9},
			p2:       []int{2, 1, 4},
			expected: "Player1",
		},
		{
			name:     "player2 wins more rounds",
			p1:       []int{1, 2, 3},
			p2:       []int{4, 2, 1},
			expected: "Player2",
		},
		{
			name:     "draw equal rounds",
			p1:       []int{5, 3, 9},
			p2:       []int{2, 7, 9},
			expected: "Draw",
		},
		{
			name:     "all rounds draw",
			p1:       []int{1, 1, 1},
			p2:       []int{1, 1, 1},
			expected: "Draw",
		},
		{
			name:     "single round p1 wins",
			p1:       []int{10},
			p2:       []int{5},
			expected: "Player1",
		},
		{
			name:     "single round p2 wins",
			p1:       []int{0},
			p2:       []int{100},
			expected: "Player2",
		},
		{
			name:     "edge cases draw",
			p1:       []int{5, 3, 9},
			p2:       []int{2, 7, 9},
			expected: "Draw",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cardGameWinner(tt.p1, tt.p2)
			if got != tt.expected {
				t.Errorf("cardGameWinner(%v, %v) = %q; want %q", tt.p1, tt.p2, got, tt.expected)
			}
		})
	}
}

func BenchmarkCardGameWinner(b *testing.B) {
	p1 := []int{5, 3, 9, 10, 2, 8, 11, 6}
	p2 := []int{2, 7, 9, 1, 3, 10, 4, 12}
	for i := 0; i < b.N; i++ {
		cardGameWinner(p1, p2)
	}
}
