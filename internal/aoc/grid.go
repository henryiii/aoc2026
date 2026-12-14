package aoc

import (
	"fmt"
	"iter"
	"slices"
	"strings"
)

// Grid is a rectangular array of cells, indexed by row then column.
type Grid[T comparable] [][]T

type Point struct {
	Row, Col int
}

var (
	Up    = Point{Row: -1}
	Right = Point{Col: 1}
	Down  = Point{Row: 1}
	Left  = Point{Col: -1}
)

// Dirs4 lists the orthogonal directions clockwise from Up.
var Dirs4 = [...]Point{Up, Right, Down, Left}

func (p Point) Add(other Point) Point {
	return Point{Row: p.Row + other.Row, Col: p.Col + other.Col}
}

func (p Point) Sub(other Point) Point {
	return Point{Row: p.Row - other.Row, Col: p.Col - other.Col}
}

func (p Point) Scale(n int) Point {
	return Point{Row: p.Row * n, Col: p.Col * n}
}

// Perp returns p rotated 90° clockwise: (dr, dc) becomes (dc, -dr).
func (p Point) Perp() Point {
	return Point{Row: p.Col, Col: -p.Row}
}

func ParseGrid(input string) Grid[byte] {
	var g Grid[byte]
	for line := range strings.Lines(input) {
		line = strings.Trim(line, "\r\n")
		if line == "" {
			continue
		}
		g = append(g, []byte(line))
	}
	return g
}

// NewGrid returns a rows×cols grid of zero values.
func NewGrid[T comparable](rows, cols int) Grid[T] {
	g := make(Grid[T], rows)
	for i := range g {
		g[i] = make([]T, cols)
	}
	return g
}

// Map returns a grid of the same shape with f applied to each cell.
func Map[T, U comparable](g Grid[T], f func(T) U) Grid[U] {
	out := make(Grid[U], len(g))
	for r, row := range g {
		out[r] = make([]U, len(row))
		for c, v := range row {
			out[r][c] = f(v)
		}
	}
	return out
}

func (g Grid[T]) Copy() Grid[T] {
	copied := make(Grid[T], len(g))
	for i, row := range g {
		copied[i] = slices.Clone(row)
	}
	return copied
}

func (g Grid[T]) InBounds(p Point) bool {
	return p.Row >= 0 && p.Row < len(g) &&
		p.Col >= 0 && p.Col < len(g[p.Row])
}

// String prints byte rows as text, bool rows as . (true) and # (false),
// and other rows with fmt.
func (g Grid[T]) String() string {
	var sb strings.Builder
	for _, row := range g {
		switch row := any(row).(type) {
		case []byte:
			sb.Write(row)
		case []bool:
			for _, v := range row {
				if v {
					sb.WriteByte('.')
				} else {
					sb.WriteByte('#')
				}
			}
		default:
			fmt.Fprint(&sb, row)
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}

// At returns the cell at p, or 0 and false if p is out of bounds.
func (g Grid[T]) At(p Point) (T, bool) {
	if !g.InBounds(p) {
		var zero T
		return zero, false
	}
	return g[p.Row][p.Col], true
}

// Get returns the cell at p, which must be in bounds.
func (g Grid[T]) Get(p Point) T {
	return g[p.Row][p.Col]
}

// All yields every cell in row-major order.
func (g Grid[T]) All() iter.Seq2[Point, T] {
	return func(yield func(Point, T) bool) {
		for row, cells := range g {
			for col, cell := range cells {
				if !yield(Point{Row: row, Col: col}, cell) {
					return
				}
			}
		}
	}
}

// Neighbors yields the in-bounds orthogonal neighbors of p, in Dirs4 order.
func (g Grid[T]) Neighbors(p Point) iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for _, d := range Dirs4 {
			if n := p.Add(d); g.InBounds(n) && !yield(n) {
				return
			}
		}
	}
}

func (g Grid[T]) Set(p Point, v T) {
	g[p.Row][p.Col] = v
}

// FindAll returns matching points in row-major order.
func (g Grid[T]) FindAll(target T) []Point {
	var results []Point
	for p, cell := range g.All() {
		if cell == target {
			results = append(results, p)
		}
	}
	return results
}

// Distances returns the steps from the nearest source to each reachable
// cell, moving orthogonally through passable cells.
func (g Grid[T]) Distances(sources []Point, passable func(T) bool) map[Point]int {
	dist := make(map[Point]int, len(sources))
	for _, s := range sources {
		dist[s] = 0
	}
	queue := slices.Clone(sources)
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for n := range g.Neighbors(p) {
			if _, seen := dist[n]; seen || !passable(g.Get(n)) {
				continue
			}
			dist[n] = dist[p] + 1
			queue = append(queue, n)
		}
	}
	return dist
}
