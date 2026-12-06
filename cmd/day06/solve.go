package main

import (
	"fmt"
	"strconv"
	"strings"
)

func process(line string) (int, []int) {
	parts := strings.Split(line, "-")
	parts2 := strings.Split(parts[1], ",")

	ends := make([]int, len(parts2))
	start, _ := strconv.Atoi(parts[0])
	for i, p := range parts2 {
		ends[i], _ = strconv.Atoi(p)
	}
	return start, ends
}

func makeConnections(input string) map[int][]int {
	connections := make(map[int][]int)
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		start, ends := process(line)
		for _, end := range ends {
			connections[start] = append(connections[start], end)
			connections[end] = append(connections[end], start)
		}
	}
	return connections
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

func getSize(connections map[int][]int) int {
	edges := make(map[int]bool)
	for node, neighbors := range connections {
		if len(neighbors) == 3 {
			edges[node] = true
		}
	}
	return len(edges)/4 + 2
}

func makeGrid(connections map[int][]int) [][]int {
	size := getSize(connections)
	grid := makeEmptyGrid(size, size)
	corner := 0
	for c := range getCorners(connections) {
		corner = c
		break
	}
	grid[0][0] = corner
	grid[0][1] = connections[corner][0]
	grid[1][0] = connections[corner][1]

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

type Position struct {
	Row int
	Col int
}

func indexGrid(grid [][]int) map[int]Position {
	positions := make(map[int]Position)
	for row, cells := range grid {
		for col, id := range cells {
			positions[id] = Position{Row: row, Col: col}
		}
	}
	return positions
}

func solve(input string) (int, string, error) {
	connections := makeConnections(input)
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
	grid := makeGrid(connections)
	positions := indexGrid(grid)

	var pos1 Position
	var pos2 Position
	var pos3 Position
	var target int

	if _, ok := positions[2026]; ok {
		// puzzle
		target = 2026
		pos1 = Position{Row: 47, Col: 30}
		pos2 = Position{Row: 29, Col: 59}
		pos3 = Position{Row: 56, Col: 35}
	} else {
		// test
		target = 7
		pos1 = Position{Row: 11, Col: 20}
		pos2 = Position{Row: 10, Col: 22}
		pos3 = Position{Row: 12, Col: 20}
	}
	c0 := positions[target]
	c1 := positions[1]
	c2 := positions[2]
	c3 := positions[3]

	// Compute c0's position in the target coords
	row2, col2 := c2.Row-c1.Row, c2.Col-c1.Col
	row3, col3 := c3.Row-c1.Row, c3.Col-c1.Col
	row0, col0 := c0.Row-c1.Row, c0.Col-c1.Col
	det := row2*col3 - row3*col2
	if det == 0 {
		return node, "", fmt.Errorf("reference nodes 1, 2, and 3 are collinear")
	}

	// Keep the basis weights scaled by det until both terms are combined.
	weight2 := row0*col3 - row3*col0
	weight3 := row2*col0 - row0*col2
	row := weight2*(pos2.Row-pos1.Row) + weight3*(pos3.Row-pos1.Row)
	col := weight2*(pos2.Col-pos1.Col) + weight3*(pos3.Col-pos1.Col)
	if row%det != 0 || col%det != 0 {
		return node, "", fmt.Errorf("target node %d has non-integer coordinates", target)
	}

	return node, fmt.Sprintf("%d,%d", pos1.Row+row/det, pos1.Col+col/det), nil
}
