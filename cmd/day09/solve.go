package main

import (
	"math/bits"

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

func solve(input string) (int, int, error) {
	grid := parseInput(input)
	for fixOne(grid) {
	}
	return computeCost(grid), 0, nil
}
