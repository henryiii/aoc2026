package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/henryiii/aoc2026/internal/aoc"
)

type Room struct {
	Recursive aoc.Grid[byte]
	Mundane   aoc.Grid[bool]
}

func (r Room) String() string {
	return fmt.Sprintf("Recursive:\n%vMundane:\n%v", r.Recursive, r.Mundane)
}

func parseLines(input string) map[byte]Room {
	var blocks []string
	for b := range strings.SplitSeq(input, "\n\n") {
		if b = strings.TrimSpace(b); b != "" {
			blocks = append(blocks, b)
		}
	}
	var rooms = make(map[byte]Room)
	for chunk := range slices.Chunk(blocks, 3) {
		name := chunk[0][6]
		rooms[name] = Room{
			Recursive: aoc.ParseGrid(chunk[1]),
			Mundane:   aoc.Map(aoc.ParseGrid(chunk[2]), func(b byte) bool { return b == '.' }),
		}
	}
	return rooms
}

// costs returns the symmetric cost between the room's four side midpoints,
// indexed in aoc.Dirs4 order (Up, Right, Down, Left). Unreachable pairs are 0.
func costs(room Room) aoc.Grid[int] {
	rows := len(room.Mundane)
	cols := len(room.Mundane[0])
	sides := [4]aoc.Point{
		{Row: 0, Col: (cols - 1) / 2},
		{Row: (rows - 1) / 2, Col: cols - 1},
		{Row: rows - 1, Col: (cols - 1) / 2},
		{Row: (rows - 1) / 2, Col: 0},
	}
	open := func(b bool) bool { return b }
	var cost = aoc.NewGrid[int](4, 4)
	for i, s := range sides[:3] {
		dist := room.Mundane.Distances([]aoc.Point{s}, open)
		for j := i + 1; j < len(sides); j++ {
			if d, ok := dist[sides[j]]; ok {
				cost.Set(aoc.Point{Row: i, Col: j}, d+1)
				cost.Set(aoc.Point{Row: j, Col: i}, d+1)
			}
		}
	}
	return cost
}

// expand returns the full open/wall grid of room name at the given level.
// Level 0 is the Mundane grid; level k places the level k-1 grid of each
// Recursive cell in that cell's position. Size is n^(level+1) on a side.
// This won't run on the full problem as it grows exponentially with the level.
func expand(rooms map[byte]Room, name byte, level int) aoc.Grid[bool] {
	room := rooms[name]
	if level == 0 {
		return room.Mundane
	}
	children := map[byte]aoc.Grid[bool]{}
	var out aoc.Grid[bool]
	for p, c := range room.Recursive.All() {
		sub, ok := children[c]
		if !ok {
			sub = expand(rooms, c, level-1)
			children[c] = sub
		}
		if out == nil {
			out = aoc.NewGrid[bool](len(room.Recursive)*len(sub), len(room.Recursive[0])*len(sub[0]))
		}
		for r, row := range sub {
			copy(out[p.Row*len(sub)+r][p.Col*len(row):], row)
		}
	}
	return out
}

// Runs on an expanded grid to compute all possible costs
func expandedCosts(grid aoc.Grid[bool]) aoc.Grid[int] {
	doors := []int{}
	for r := range grid {
		if grid[r][0] {
			doors = append(doors, r)
		}
	}
	cost := aoc.NewGrid[int](len(doors), len(doors))
	open := func(b bool) bool { return b }
	for i, d := range doors {
		dist := grid.Distances([]aoc.Point{{Row: d, Col: 0}}, open)
		for j, dd := range doors {
			if d, ok := dist[aoc.Point{Row: dd, Col: len(grid[0]) - 1}]; ok {
				cost.Set(aoc.Point{Row: i, Col: j}, d)
			}
		}
	}
	return cost
}

type door struct {
	cell aoc.Point
	side int // index into aoc.Dirs4
}

// The outer door on a side is that side's door on the middle cell.
func outerDoor(layout aoc.Grid[byte], side int) door {
	mid := aoc.Point{Row: len(layout) / 2, Col: len(layout[0]) / 2}
	return door{cell: mid.Add(aoc.Dirs4[side].Scale(len(layout) / 2)), side: side}
}

// neighbors returns the edges out of d, for aoc.Dijkstra.
func neighbors(layout aoc.Grid[byte], child func(byte) aoc.Grid[int], d door) map[door]int {
	out := map[door]int{}
	// Through this cell, to its other doors.
	sum := child(layout.Get(d.cell))
	for s := range 4 {
		if w := sum.Get(aoc.Point{Row: d.side, Col: s}); s != d.side && w > 0 {
			out[door{d.cell, s}] = w
		}
	}
	// Across the shared edge, to the opposite door of the next cell.
	if next := d.cell.Add(aoc.Dirs4[d.side]); layout.InBounds(next) {
		out[door{next, (d.side + 2) % 4}] = 0
	}
	return out
}

// This assumes that middle doors are required (which is shown true on a few levels with expandedCosts)
func compose(layout aoc.Grid[byte], child func(byte) aoc.Grid[int]) aoc.Grid[int] {
	next := func(d door) map[door]int { return neighbors(layout, child, d) }
	cost := aoc.NewGrid[int](4, 4)
	for i := range 3 {
		dist := aoc.Dijkstra([]door{outerDoor(layout, i)}, next)
		for j := i + 1; j < 4; j++ {
			if d, ok := dist[outerDoor(layout, j)]; ok {
				cost.Set(aoc.Point{Row: i, Col: j}, d)
				cost.Set(aoc.Point{Row: j, Col: i}, d)
			}
		}
	}
	return cost
}

type key struct {
	name  byte
	level int
}

type solver struct {
	rooms map[byte]Room
	memo  map[key]aoc.Grid[int]
}

func newSolver(rooms map[byte]Room) *solver {
	return &solver{rooms: rooms, memo: map[key]aoc.Grid[int]{}}
}

// summary returns the 4×4 side-to-side costs of room name expanded to level.
// The returned grid is cached: do not change it.
func (s *solver) summary(name byte, level int) aoc.Grid[int] {
	k := key{name, level}
	if v, ok := s.memo[k]; ok {
		return v
	}
	var v aoc.Grid[int]
	if level == 0 {
		v = costs(s.rooms[name])
	} else {
		v = compose(s.rooms[name].Recursive, func(c byte) aoc.Grid[int] {
			return s.summary(c, level-1)
		})
	}
	s.memo[k] = v
	return v
}

func solve(input string) (int, int, error) {
	rooms := parseLines(input)
	costs := newSolver(rooms).summary('T', 9)
	left, right := 3, 1 // indices in aoc.Dirs4
	return costs.Get(aoc.Point{Row: left, Col: right}) - 1, 0, nil
}
