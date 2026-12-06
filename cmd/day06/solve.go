package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/henryiii/aoc2026/internal/aoc"
)

func makeConnections(input string) (map[int][]int, error) {
	connections := make(map[int][]int)
	lineNumber := 0
	for line := range strings.Lines(input) {
		lineNumber++
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		left, right, ok := strings.Cut(line, "-")
		if !ok {
			return nil, fmt.Errorf("line %d: missing '-' separator", lineNumber)
		}
		start, err := strconv.Atoi(left)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid start node: %w", lineNumber, err)
		}
		for field := range strings.SplitSeq(right, ",") {
			end, err := strconv.Atoi(field)
			if err != nil {
				return nil, fmt.Errorf("line %d: invalid end node: %w", lineNumber, err)
			}
			connections[start] = append(connections[start], end)
			connections[end] = append(connections[end], start)
		}
	}
	return connections, nil
}

func getCorners(connections map[int][]int) map[int]bool {
	corners := make(map[int]bool)
	for node, neighbors := range connections {
		if len(neighbors) == 2 {
			corners[node] = true
		}
	}
	return corners
}

func grow(connections map[int][]int, init map[int]bool) map[int]bool {
	grown := make(map[int]bool)
	for node := range init {
		grown[node] = true
	}
	for node := range init {
		for _, neighbor := range connections[node] {
			grown[neighbor] = true
		}
	}
	return grown
}

func invert(universe map[int][]int, input map[int]bool) map[int]bool {
	inverted := make(map[int]bool)
	for node := range universe {
		if !input[node] {
			inverted[node] = true
		}
	}
	return inverted
}

func makeEmptyGrid(rows, cols int) [][]int {
	grid := make([][]int, rows)
	for i := range grid {
		grid[i] = make([]int, cols)
	}
	return grid
}

func makeGrid(connections map[int][]int, size int) [][]int {
	var corner int
	var cornerNeighbors []int
	for node, neighbors := range connections {
		if len(neighbors) == 2 {
			corner, cornerNeighbors = node, neighbors
			break
		}
	}
	if cornerNeighbors == nil {
		panic("expected a corner node")
	}

	grid := makeEmptyGrid(size, size)
	grid[0][0] = corner
	grid[0][1] = cornerNeighbors[0]
	grid[1][0] = cornerNeighbors[1]

	for i := 2; i < size; i++ {
		grid[0][i] = nextEdgeNode(connections, grid[0][i-1], grid[0][i-2])
		grid[i][0] = nextEdgeNode(connections, grid[i-1][0], grid[i-2][0])
	}

	for row := 1; row < size; row++ {
		for col := 1; col < size; col++ {
			above := grid[row-1][col]
			left := grid[row][col-1]
			diagonal := grid[row-1][col-1]

			grid[row][col] = sharedNeighbor(
				connections[above], connections[left], diagonal,
			)
		}
	}

	return grid
}

func nextEdgeNode(connections map[int][]int, current, previous int) int {
	for _, neighbor := range connections[current] {
		if neighbor != previous && len(connections[neighbor]) <= 3 {
			return neighbor
		}
	}
	panic("expected a next edge node")
}

func sharedNeighbor(a, b []int, diagonal int) int {
	for _, candidate := range a {
		if candidate == diagonal {
			continue
		}
		for _, neighbor := range b {
			if candidate == neighbor {
				return candidate
			}
		}
	}
	panic("expected a shared neighbor")
}

func indexGrid(grid [][]int) map[int]aoc.Point {
	positions := make(map[int]aoc.Point)
	for row, cells := range grid {
		for col, id := range cells {
			positions[id] = aoc.Point{Row: row, Col: col}
		}
	}
	return positions
}

func solve(input string, target int, references [3]aoc.Point) (int, string, error) {
	connections, err := makeConnections(input)
	if err != nil {
		return 0, "", err
	}
	nodeCount := len(connections)
	size := int(math.Sqrt(float64(nodeCount)))

	corners := getCorners(connections)
	for len(invert(connections, corners)) > 1 {
		corners = grow(connections, corners)
	}
	ans := invert(connections, corners)
	if len(ans) != 1 {
		return 0, "0,0", fmt.Errorf("unexpected number of remaining nodes: %d", len(ans))
	}

	var node int
	for n := range ans {
		node = n
	}

	// Part 2
	grid := makeGrid(connections, size)
	positions := indexGrid(grid)

	origin := positions[1]
	basis2 := positions[2].Sub(origin)
	basis3 := positions[3].Sub(origin)
	offset := positions[target].Sub(origin)
	det := basis2.Row*basis3.Col - basis3.Row*basis2.Col

	// Keep the basis weights scaled by det until both terms are combined.
	weight2 := offset.Row*basis3.Col - basis3.Row*offset.Col
	weight3 := basis2.Row*offset.Col - offset.Row*basis2.Col
	refOrigin := references[0]
	scaledOffset := references[1].Sub(refOrigin).Scale(weight2).
		Add(references[2].Sub(refOrigin).Scale(weight3))

	return node, fmt.Sprintf("%d,%d", refOrigin.Row+scaledOffset.Row/det, refOrigin.Col+scaledOffset.Col/det), nil
}
