package main

import (
	"errors"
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

type direction struct {
	bit, opposite int
	delta         aoc.Point
}

var dirs = [...]direction{
	{up, down, aoc.Up},
	{right, left, aoc.Right},
	{down, up, aoc.Down},
	{left, right, aoc.Left},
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
var pipeByChar = func() (table [256]pipe) {
	for _, p := range pipes {
		table[p.ch] = p
	}
	return table
}()

func isPipe(c byte) bool {
	return pipeByChar[c].mask != 0
}

// exit returns the first direction in mask other than except.
func exit(mask, except int) direction {
	for _, d := range dirs {
		if mask&d.bit != 0 && d.bit != except {
			return d
		}
	}
	return dirs[0]
}

// candidates returns the pipes that fit the '.' at p.
func candidates(grid aoc.Grid[byte], p aoc.Point) []byte {
	open, required := 0, 0
	for _, d := range dirs {
		// Out of bounds gives 0, which is not '.' and has no openings.
		n, _ := grid.At(p.Add(d.delta))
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

func computeCost(grid aoc.Grid[byte]) int {
	cost := 0
	for p, cell := range grid.All() {
		cost += pipeByChar[cell].cost * (1 + p.Row + 1000*p.Col)
	}
	return cost
}

// pipeCells returns the number of pipes and the position of the first one.
func pipeCells(grid aoc.Grid[byte]) (count int, first aoc.Point) {
	for p, cell := range grid.All() {
		if isPipe(cell) {
			if count == 0 {
				first = p
			}
			count++
		}
	}
	return count, first
}

// walk follows the pipes from start and adds each cell to seen.
// It returns the length of the loop, or false if the path breaks first.
// Each pipe has two ends, so the walk either breaks or gets back to start.
func walk(grid aoc.Grid[byte], start aoc.Point, seen map[aoc.Point]bool) (int, bool) {
	cell, _ := grid.At(start)
	dir := exit(pipeByChar[cell].mask, 0)
	seen[start] = true
	current := start
	for steps := 1; ; steps++ {
		current = current.Add(dir.delta)
		cell, _ := grid.At(current)
		mask := pipeByChar[cell].mask
		if mask&dir.opposite == 0 {
			return 0, false
		}
		if current == start {
			return steps, true
		}
		seen[current] = true
		dir = exit(mask, dir.opposite)
	}
}

func singleCircuit(grid aoc.Grid[byte]) bool {
	count, start := pipeCells(grid)
	if count == 0 {
		return false
	}
	n, closed := walk(grid, start, map[aoc.Point]bool{})
	return closed && n == count
}

// mostConstrained returns the '.' with the fewest candidates.
// It returns false if no '.' is left.
func mostConstrained(grid aoc.Grid[byte]) (aoc.Point, []byte, bool) {
	var best aoc.Point
	var bestFits []byte
	found := false
	for p, cell := range grid.All() {
		if cell != '.' {
			continue
		}
		fits := candidates(grid, p)
		if !found || len(fits) < len(bestFits) {
			best, bestFits, found = p, fits, true
			if len(fits) <= 2 {
				return best, bestFits, true // after propagate, nothing beats 2
			}
		}
	}
	return best, bestFits, found
}

// solver fills cells in place. The trail lists the filled cells,
// so that a failed guess can be undone.
type solver struct {
	grid   aoc.Grid[byte]
	trail  []aoc.Point
	target int // cells that must end up on the loop: pipes and '.'
}

func (s *solver) place(p aoc.Point, ch byte) {
	s.grid.Set(p, ch)
	s.trail = append(s.trail, p)
}

// undo clears every cell placed after the trail had length mark.
func (s *solver) undo(mark int) {
	for _, p := range s.trail[mark:] {
		s.grid.Set(p, '.')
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
		if s.grid.Get(p) != '.' {
			continue
		}
		switch fits := candidates(s.grid, p); len(fits) {
		case 0:
			ok = false
		case 1:
			s.place(p, fits[0])
			todo = slices.AppendSeq(todo, s.grid.Neighbors(p))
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
		if s.propagate(slices.Collect(s.grid.Neighbors(at))) && !s.closesEarlyLoop(mark) && s.search() {
			return true
		}
		s.undo(mark)
	}
	return false
}

// fullySolve fills every '.' in place so that the pipes form one loop.
func fullySolve(grid aoc.Grid[byte]) bool {
	numPipes, _ := pipeCells(grid)
	dots := grid.FindAll('.')
	s := &solver{grid: grid, target: numPipes + len(dots)}
	return s.propagate(dots) && !s.closesEarlyLoop(0) && s.search()
}

func solve(input string) (int, int, error) {
	grid := aoc.ParseGrid(input)
	// Part A keeps cells with no candidates.
	(&solver{grid: grid}).propagate(grid.FindAll('.'))
	solved := grid.Copy()
	if !fullySolve(solved) {
		return 0, 0, errors.New("no single circuit found")
	}
	return computeCost(grid), computeCost(solved), nil
}

// pipeGrid prints pipes with box-drawing characters.
type pipeGrid aoc.Grid[byte]

func (g pipeGrid) String() string {
	var sb strings.Builder
	for _, row := range g {
		for _, c := range row {
			if p := pipeByChar[c]; p.box != 0 {
				sb.WriteRune(p.box)
			} else {
				sb.WriteByte(c)
			}
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
