package aoc

import (
	"iter"
	"slices"
	"strings"
)

type Grid [][]byte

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

func ParseGrid(input string) Grid {
	var g Grid
	for line := range strings.Lines(input) {
		line = strings.Trim(line, "\r\n")
		if line == "" {
			continue
		}
		g = append(g, []byte(line))
	}
	return g
}

func (g Grid) Copy() Grid {
	copied := make(Grid, len(g))
	for i, row := range g {
		copied[i] = slices.Clone(row)
	}
	return copied
}

func (g Grid) InBounds(p Point) bool {
	return p.Row >= 0 && p.Row < len(g) &&
		p.Col >= 0 && p.Col < len(g[p.Row])
}

// String implements fmt.Stringer.
func (g Grid) String() string {
	var sb strings.Builder
	for _, row := range g {
		sb.Write(row)
		sb.WriteByte('\n')
	}
	return sb.String()
}

// At returns the cell at p, or 0 and false if p is out of bounds.
func (g Grid) At(p Point) (byte, bool) {
	if !g.InBounds(p) {
		return 0, false
	}
	return g[p.Row][p.Col], true
}

// All yields every cell in row-major order.
func (g Grid) All() iter.Seq2[Point, byte] {
	return func(yield func(Point, byte) bool) {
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
func (g Grid) Neighbors(p Point) iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for _, d := range Dirs4 {
			if n := p.Add(d); g.InBounds(n) && !yield(n) {
				return
			}
		}
	}
}

func (g Grid) Set(p Point, b byte) {
	g[p.Row][p.Col] = b
}

// FindAll returns matching points in row-major order.
func (g Grid) FindAll(target byte) []Point {
	var results []Point
	for p, cell := range g.All() {
		if cell == target {
			results = append(results, p)
		}
	}
	return results
}
