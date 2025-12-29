package main

import (
	"testing"
)

/*
Implement a Breadth-First Search (BFS) traversal on a graph.

Problem Description:
You are given an undirected graph represented as an adjacency list.
Your task is to perform BFS traversal starting from a given node.

Requirements:
- Implement BFS manually (DO NOT use any graph library).
- Use a queue-based BFS approach.
- The graph is undirected.
- Traversal must follow FIFO order strictly.
- Return the BFS traversal as []int.

Example:
graph = {
    0: {1, 2},
    1: {0, 3},
    2: {0},
    3: {1},
}
start = 0

Output → []int{0, 1, 2, 3}

Task:
1. Implement the function:
       func BFS(graph map[int][]int, start int) []int
2. Explain the algorithm, time complexity, and space complexity.
*/

func BFS(graph map[int][]int, start int) []int {

	queue := []int{start}
	visited := map[int]bool{}
	visited[start] = true

	output := []int{}

	/*
		 	0: {4, 5},
			4: {0, 1, 2},
			5: {0},
			1: {4},
			2: {4, 3},
			3: {2},

			queue = [0]
			output = [0]

			- 0
			visited = {0}
			queue = []
			output = [0]
			neighbour = [4,5]
			queue = [4,5]

			- 4
			visited = {0,4}
			queue = [5]
			output = [0,4]
			neighbour = [0,1,2]
			queue = [5,1,2]

			- 5
			visited = {0,4,5}
			queue = [1,2]
			output = [0,4,5]
			neighbour = [0]
			queue = [1,2]

			- 1
			visited = 1
			queue = [2]
			output = [0,4,5,1]
			neighbour = [4]
			queue = [2]


	*/

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		output = append(output, node)

		for i := 0; i < len(graph[node]); i++ {
			if !visited[graph[node][i]] {
				visited[graph[node][i]] = true
				queue = append(queue, graph[node][i])
			}
		}
	}

	return output
}

func TestBFS(t *testing.T) {
	tests := []struct {
		name     string
		graph    map[int][]int
		start    int
		expected []int
	}{
		{
			name: "simple graph",
			graph: map[int][]int{
				0: {1, 2},
				1: {0, 3},
				2: {0},
				3: {1},
			},
			start:    0,
			expected: []int{0, 1, 2, 3},
		},
		{
			name: "graph with branching",
			graph: map[int][]int{
				0: {4, 5},
				4: {0, 1, 2},
				5: {0},
				1: {4},
				2: {4, 3},
				3: {2},
			},
			start:    0,
			expected: []int{0, 4, 5, 1, 2, 3},
		},
		{
			name: "single node",
			graph: map[int][]int{
				7: {},
			},
			start:    7,
			expected: []int{7},
		},
		{
			name: "line graph",
			graph: map[int][]int{
				0: {1},
				1: {0, 2},
				2: {1, 3},
				3: {2},
			},
			start:    0,
			expected: []int{0, 1, 2, 3},
		},
		{
			name: "two clusters (connected assumption)",
			graph: map[int][]int{
				10: {20},
				20: {10, 30},
				30: {20, 40},
				40: {30},
			},
			start:    10,
			expected: []int{10, 20, 30, 40},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BFS(tt.graph, tt.start)

			if len(got) != len(tt.expected) {
				t.Fatalf("BFS() length mismatch. got=%v expected=%v", got, tt.expected)
			}

			for i := range got {
				if got[i] != tt.expected[i] {
					t.Fatalf("BFS() = %v; expected %v", got, tt.expected)
				}
			}
		})
	}
}

func BenchmarkBFS(b *testing.B) {
	graph := map[int][]int{}
	for i := 0; i < 5000; i++ {
		graph[i] = []int{i + 1}
	}
	graph[5000] = []int{}

	for i := 0; i < b.N; i++ {
		BFS(graph, 0)
	}
}
