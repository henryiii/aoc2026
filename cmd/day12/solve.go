package main

import (
	"slices"
	"strings"

	"github.com/henryiii/aoc2026/internal/aoc"
)

type Room struct {
	Recursive aoc.Grid[byte]
	Mundane   aoc.Grid[bool]
}

func parseLines(input string) map[byte]Room {
	var blocks []string
	for b := range strings.SplitSeq(input, "\n\n") {
		if b = strings.TrimSpace(b); b != "" {
			blocks = append(blocks, b)
		}
	}
	rooms := map[byte]Room{}
	for chunk := range slices.Chunk(blocks, 3) {
		name := chunk[0][6]
		rooms[name] = Room{
			Recursive: aoc.ParseGrid(chunk[1]),
			Mundane:   aoc.Map(aoc.ParseGrid(chunk[2]), func(b byte) bool { return b == '.' }),
		}
	}
	return rooms
}

// Costs holds the cost between the four side doors of a room, indexed in
// aoc.Dirs4 order (Up, Right, Down, Left). Unreachable pairs are 0.
type Costs [4][4]int

// sideDoor returns the midpoint of a side of an n×n grid.
func sideDoor(n, side int) aoc.Point {
	mid := aoc.Point{Row: n / 2, Col: n / 2}
	return mid.Add(aoc.Dirs4[side].Scale(n / 2))
}

// costs counts the cells on the shortest path between each pair of side doors.
func costs(grid aoc.Grid[bool]) Costs {
	open := func(b bool) bool { return b }
	var cost Costs
	for i := range 4 {
		dist := grid.Distances([]aoc.Point{sideDoor(len(grid), i)}, open)
		for j := range 4 {
			if d, ok := dist[sideDoor(len(grid), j)]; ok && i != j {
				cost[i][j] = d + 1
			}
		}
	}
	return cost
}

type door struct {
	cell aoc.Point
	side int // index into aoc.Dirs4
}

// compose returns the costs of a room from the costs of the rooms in its
// layout. It assumes that paths go from cell to cell only through side doors
// (the tests check this against the expanded grid).
func compose(layout aoc.Grid[byte], child map[byte]Costs) Costs {
	next := func(d door) map[door]int {
		out := map[door]int{}
		// Through this cell, to its other doors.
		for side, w := range child[layout.Get(d.cell)][d.side] {
			if w > 0 {
				out[door{d.cell, side}] = w
			}
		}
		// Across the shared edge, to the opposite door of the next cell.
		if cell := d.cell.Add(aoc.Dirs4[d.side]); layout.InBounds(cell) {
			out[door{cell, (d.side + 2) % 4}] = 0
		}
		return out
	}
	outer := func(side int) door { return door{sideDoor(len(layout), side), side} }
	var cost Costs
	// Costs are symmetric, thus the last side needs no search.
	for i := range 3 {
		dist := aoc.Dijkstra([]door{outer(i)}, next)
		for j := i + 1; j < 4; j++ {
			cost[i][j] = dist[outer(j)]
			cost[j][i] = cost[i][j]
		}
	}
	return cost
}

// summaries returns the costs of each room expanded to the given level.
func summaries(rooms map[byte]Room, level int) map[byte]Costs {
	sums := map[byte]Costs{}
	for name, room := range rooms {
		sums[name] = costs(room.Mundane)
	}
	for range level {
		next := map[byte]Costs{}
		for name, room := range rooms {
			next[name] = compose(room.Recursive, sums)
		}
		sums = next
	}
	return sums
}

func solve(input string) (int, int, error) {
	rooms := parseLines(input)
	left, right := 3, 1 // indices in aoc.Dirs4
	return summaries(rooms, 9)['T'][left][right] - 1, 0, nil
}
