package main

import (
	"errors"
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

type pipe struct {
	ch   byte
	mask int
	cost int
	box  rune
}

var pipes = []pipe{
	{'|', up | down, 2, '│'},
	{'-', left | right, 3, '─'},
	{'F', right | down, 5, '┌'},
	{'7', down | left, 7, '┐'},
	{'L', up | right, 11, '└'},
	{'J', up | left, 13, '┘'},
}

// pipeByChar gives the zero pipe (no openings, no cost) for non-pipes.
var pipeByChar = map[byte]pipe{}

func init() {
	for _, p := range pipes {
		pipeByChar[p.ch] = p
	}
}

func isPipe(c byte) bool {
	return pipeByChar[c].mask != 0
}

func parseInput(input string) aoc.Grid {
	return aoc.ParseGrid(input)
}

// candidates returns the pipes that fit the '.' at (r, c).
func candidates(grid aoc.Grid, r, c int) []byte {
	open, required := 0, 0
	for _, d := range dirs {
		n := grid.AtDefault(r+d.delta.Row, c+d.delta.Col, '#')
		switch {
		case n == '.':
			open |= d.bit
		case pipeByChar[n].mask&d.opposite != 0:
			open |= d.bit
			required |= d.bit
		}
	}
	var fits []byte
	for _, p := range pipes {
		if p.mask&required == required && p.mask&^open == 0 {
			fits = append(fits, p.ch)
		}
	}
	return fits
}

// fixOne replaces the first '.' that has exactly one possible pipe.
func fixOne(grid aoc.Grid) bool {
	for r, row := range grid {
		for c, cell := range row {
			if cell != '.' {
				continue
			}
			if fits := candidates(grid, r, c); len(fits) == 1 {
				row[c] = fits[0]
				return true
			}
		}
	}
	return false
}

func computeCost(grid aoc.Grid) int {
	cost := 0
	for y, row := range grid {
		for x, c := range row {
			cost += pipeByChar[c].cost * (1 + y + 1000*x)
		}
	}
	return cost
}

// pipeCells returns the number of pipes and the position of the first one.
func pipeCells(grid aoc.Grid) (count int, first aoc.Point) {
	for r, row := range grid {
		for c, cell := range row {
			if isPipe(cell) {
				if count == 0 {
					first = aoc.Point{Row: r, Col: c}
				}
				count++
			}
		}
	}
	return count, first
}

func singleCircuit(grid aoc.Grid) bool {
	numberOfPipes, start := pipeCells(grid)
	if numberOfPipes == 0 {
		return false
	}
	startMask := pipeByChar[grid[start.Row][start.Col]].mask
	// Leave the start through its first opening.
	dir := dirs[0]
	for _, d := range dirs {
		if startMask&d.bit != 0 {
			dir = d
			break
		}
	}
	current := start
	for visited := range numberOfPipes {
		current = current.Add(dir.delta)
		cell, ok := grid.At(current.Row, current.Col)
		mask := pipeByChar[cell].mask
		if !ok || mask&dir.opposite == 0 {
			return false
		}
		if current == start {
			return visited+1 == numberOfPipes
		}
		// Leave through the opening we did not enter by.
		for _, d := range dirs {
			if mask&d.bit != 0 && d.bit != dir.opposite {
				dir = d
				break
			}
		}
	}
	return false
}

func fullySolve(grid aoc.Grid) (aoc.Grid, bool) {
	for fixOne(grid) {
	}
	// Try each pipe that fits the first '.', recursively.
	for r, row := range grid {
		for c, cell := range row {
			if cell != '.' {
				continue
			}
			for _, p := range candidates(grid, r, c) {
				next := grid.Copy()
				next[r][c] = p
				if solved, ok := fullySolve(next); ok {
					return solved, true
				}
			}
			return grid, false
		}
	}
	return grid, singleCircuit(grid)
}

func solve(input string) (int, int, error) {
	grid := parseInput(input)
	for fixOne(grid) {
	}
	solved, ok := fullySolve(grid.Copy())
	if !ok {
		return 0, 0, errors.New("no single circuit found")
	}
	return computeCost(grid), computeCost(solved), nil
}

// pipeGrid prints pipes with box-drawing characters.
type pipeGrid aoc.Grid

func (g pipeGrid) String() string {
	var sb strings.Builder
	for _, row := range g {
		for _, c := range row {
			if p, ok := pipeByChar[c]; ok {
				sb.WriteRune(p.box)
			} else {
				sb.WriteByte(c)
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
