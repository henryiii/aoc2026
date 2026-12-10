package main

import (
	"math/bits"
	"slices"
	"strings"

	"github.com/henryiii/aoc2026/internal/aoc"
)

const (
	up = 1 << iota
	right
	down
	left
)

var dirs = [...]struct {
	bit, opposite int
	delta         aoc.Point
}{
	{up, down, aoc.Point{Row: -1}},
	{right, left, aoc.Point{Col: 1}},
	{down, up, aoc.Point{Row: 1}},
	{left, right, aoc.Point{Col: -1}},
}

var openings = map[byte]int{
	'|': up | down,
	'-': left | right,
	'L': up | right,
	'F': right | down,
	'7': down | left,
	'J': up | left,
}

var pipeChars = []byte("|-LF7J")

var pipeFor = map[int]byte{}

func init() {
	for pipe, mask := range openings {
		pipeFor[mask] = pipe
	}
}

func parseInput(input string) aoc.Grid {
	return aoc.ParseGrid(input)
}

// fixOne replaces the first '.' that has exactly one possible pipe.
func fixOne(grid aoc.Grid) bool {
	for r, row := range grid {
		for c, cell := range row {
			if cell != '.' {
				continue
			}
			open, required := 0, 0
			for _, d := range dirs {
				n := grid.AtDefault(r+d.delta.Row, c+d.delta.Col, '#')
				switch {
				case n == '.':
					open |= d.bit
				case openings[n]&d.opposite != 0:
					open |= d.bit
					required |= d.bit
				}
			}
			if bits.OnesCount(uint(required)) == 2 {
				open = required
			}
			if pipe, ok := pipeFor[open]; ok {
				row[c] = pipe
				return true
			}
		}
	}
	return false
}

func cellCost(c byte) int {
	switch c {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	default:
		return 0
	}
}

func computeCost(grid aoc.Grid) int {
	cost := 0
	for y, row := range grid {
		for x, c := range row {
			cost += cellCost(c) * (1 + y + 1000*x)
		}
	}
	return cost
}

func countPipes(grid aoc.Grid) int {
	count := 0
	for _, row := range grid {
		for _, c := range row {
			if slices.Contains(pipeChars, c) {
				count++
			}
		}
	}
	return count
}

func findAPipe(grid aoc.Grid) (aoc.Point, byte) {
	for r, row := range grid {
		for c, cell := range row {
			if slices.Contains(pipeChars, cell) {
				return aoc.Point{Row: r, Col: c}, cell
			}
		}
	}
	panic("no pipe found")
}

func singleCircuit(grid aoc.Grid) bool {
	numberOfPipes := countPipes(grid)
	start, startPipe := findAPipe(grid)
	// Leave the start through its first opening.
	dir := dirs[0]
	for _, d := range dirs {
		if openings[startPipe]&d.bit != 0 {
			dir = d
			break
		}
	}
	current := start
	for visited := range numberOfPipes {
		current = current.Add(dir.delta)
		pipe, ok := grid.At(current.Row, current.Col)
		// Non-pipes have no openings, so this also rejects them.
		if !ok || openings[pipe]&dir.opposite == 0 {
			return false
		}
		if current == start {
			return visited+1 == numberOfPipes
		}
		// Leave through the opening we did not enter by.
		for _, d := range dirs {
			if openings[pipe]&d.bit != 0 && d.bit != dir.opposite {
				dir = d
				break
			}
		}
	}
	return false
}

func fullySolve(grid aoc.Grid) (aoc.Grid, bool) {
	// Solve as far as possible
	for fixOne(grid) {
	}
	// Find the next "." and try all possible pipes recursively
	for r, row := range grid {
		for c, cell := range row {
			if cell != '.' {
				continue
			}
			for _, pipe := range pipeChars {
				mask := openings[pipe]
				// Check if this pipe can fit here
				open := 0
				required := 0
				for _, d := range dirs {
					n := grid.AtDefault(r+d.delta.Row, c+d.delta.Col, '#')
					switch {
					case n == '.':
						open |= d.bit
					case openings[n]&d.opposite != 0:
						open |= d.bit
						required |= d.bit
					}
				}
				if bits.OnesCount(uint(required)) == 2 {
					open = required
				}
				if mask&required == required && mask&^open == 0 {
					next := grid.Copy()
					next[r][c] = pipe
					if solved, ok := fullySolve(next); ok {
						return solved, true
					}
				}
			}
			// If no pipe fits, backtrack
			return grid, false
		}
	}
	return grid, singleCircuit(grid)
}

func solve(input string) (int, int, error) {
	origGrid := parseInput(input)
	grid := origGrid.Copy()
	for fixOne(grid) {
	}
	fullySolvedGrid, _ := fullySolve(grid.Copy())
	return computeCost(grid), computeCost(fullySolvedGrid), nil
}

var boxChars = map[byte]rune{
	'|': '│',
	'-': '─',
	'F': '┌',
	'7': '┐',
	'L': '└',
	'J': '┘',
}

// pipeGrid prints pipes with box-drawing characters.
type pipeGrid aoc.Grid

func (g pipeGrid) String() string {
	var sb strings.Builder
	for _, row := range g {
		for _, c := range row {
			if r, ok := boxChars[c]; ok {
				sb.WriteRune(r)
			} else {
				sb.WriteByte(c)
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
