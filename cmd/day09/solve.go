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

// walk follows the pipes from start and adds each cell to seen.
// It returns the length of the loop, or false if the path breaks first.
// Each pipe has two ends, so the walk either breaks or gets back to start.
func walk(grid aoc.Grid, start aoc.Point, seen map[aoc.Point]bool) (int, bool) {
	mask := pipeByChar[grid[start.Row][start.Col]].mask
	dir := dirs[0]
	for _, d := range dirs {
		if mask&d.bit != 0 {
			dir = d
			break
		}
	}
	seen[start] = true
	current := start
	for steps := 1; ; steps++ {
		current = current.Add(dir.delta)
		cell, ok := grid.At(current.Row, current.Col)
		mask = pipeByChar[cell].mask
		if !ok || mask&dir.opposite == 0 {
			return 0, false
		}
		if current == start {
			return steps, true
		}
		seen[current] = true
		// Leave through the opening we did not enter by.
		for _, d := range dirs {
			if mask&d.bit != 0 && d.bit != dir.opposite {
				dir = d
				break
			}
		}
	}
}

func singleCircuit(grid aoc.Grid) bool {
	count, start := pipeCells(grid)
	if count == 0 {
		return false
	}
	n, closed := walk(grid, start, map[aoc.Point]bool{})
	return closed && n == count
}

func neighbours(grid aoc.Grid, p aoc.Point) []aoc.Point {
	var ns []aoc.Point
	for _, d := range dirs {
		if n := p.Add(d.delta); grid.InBounds(n.Row, n.Col) {
			ns = append(ns, n)
		}
	}
	return ns
}

// mostConstrained returns the '.' with the fewest candidates.
// It returns false if no '.' is left.
func mostConstrained(grid aoc.Grid) (aoc.Point, []byte, bool) {
	var best aoc.Point
	var bestFits []byte
	found := false
	for r, row := range grid {
		for c, cell := range row {
			if cell != '.' {
				continue
			}
			fits := candidates(grid, r, c)
			if !found || len(fits) < len(bestFits) {
				best, bestFits, found = aoc.Point{Row: r, Col: c}, fits, true
				if len(fits) <= 2 {
					return best, bestFits, true // after propagate, nothing beats 2
				}
			}
		}
	}
	return best, bestFits, found
}

// solver fills cells in place. The trail lists the filled cells,
// so that a failed guess can be undone.
type solver struct {
	grid   aoc.Grid
	trail  []aoc.Point
	target int // cells that must end up on the loop: pipes and '.'
}

func (s *solver) place(p aoc.Point, ch byte) {
	s.grid[p.Row][p.Col] = ch
	s.trail = append(s.trail, p)
}

// undo clears every cell placed after the trail had length mark.
func (s *solver) undo(mark int) {
	for _, p := range s.trail[mark:] {
		s.grid[p.Row][p.Col] = '.'
	}
	s.trail = s.trail[:mark]
}

// propagate places every forced pipe, starting from the cells in todo.
// It returns false if some '.' has no candidates. It still places the
// other forced pipes in that case, as part A needs.
func (s *solver) propagate(todo []aoc.Point) bool {
	ok := true
	for len(todo) > 0 {
		p := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if s.grid[p.Row][p.Col] != '.' {
			continue
		}
		switch fits := candidates(s.grid, p.Row, p.Col); len(fits) {
		case 0:
			ok = false
		case 1:
			s.place(p, fits[0])
			todo = append(todo, neighbours(s.grid, p)...)
		}
	}
	return ok
}

// closesEarlyLoop reports whether a cell placed after mark closes a loop
// that does not hold every cell. A new loop must go through a new cell.
func (s *solver) closesEarlyLoop(mark int) bool {
	// A cell seen in an earlier walk is on an open path or a checked loop.
	seen := map[aoc.Point]bool{}
	for _, p := range s.trail[mark:] {
		if seen[p] {
			continue
		}
		if n, closed := walk(s.grid, p, seen); closed && n != s.target {
			return true
		}
	}
	return false
}

// search guesses a pipe for the most constrained '.', recursively.
// It leaves the grid filled if it succeeds and undone if it fails.
func (s *solver) search() bool {
	at, fits, ok := mostConstrained(s.grid)
	if !ok {
		return singleCircuit(s.grid)
	}
	mark := len(s.trail)
	for _, ch := range fits {
		s.place(at, ch)
		if s.propagate(neighbours(s.grid, at)) && !s.closesEarlyLoop(mark) && s.search() {
			return true
		}
		s.undo(mark)
	}
	return false
}

// fullySolve fills every '.' so that the pipes form one loop.
// It changes grid.
func fullySolve(grid aoc.Grid) (aoc.Grid, bool) {
	numPipes, _ := pipeCells(grid)
	dots := grid.FindAll('.')
	s := &solver{grid: grid, target: numPipes + len(dots)}
	if !s.propagate(dots) || s.closesEarlyLoop(0) {
		return grid, false
	}
	return grid, s.search()
}

func solve(input string) (int, int, error) {
	grid := parseInput(input)
	// Part A keeps cells with no candidates.
	(&solver{grid: grid}).propagate(grid.FindAll('.'))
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
