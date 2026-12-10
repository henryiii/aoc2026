package aoc

import (
	"slices"
	"strings"
)

type Grid [][]byte

type Point struct {
	Row, Col int
}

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

func (g Grid) InBounds(row, col int) bool {
	return row >= 0 && row < len(g) &&
		col >= 0 && col < len(g[row])
}

// Support convertion to string / printing
func (g Grid) String() string {
	var sb strings.Builder
	for _, row := range g {
		sb.Write(row)
		sb.WriteByte('\n')
	}
	return sb.String()
}

func (g Grid) At(row, col int) (byte, bool) {
	if !g.InBounds(row, col) {
		return 0, false
	}
	return g[row][col], true
}

func (g Grid) AtDefault(row, col int, def byte) byte {
	if !g.InBounds(row, col) {
		return def
	}
	return g[row][col]
}

// FindAll returns matching points in row-major order.
func (g Grid) FindAll(target byte) []Point {
	var results []Point
	for row, cells := range g {
		for col, cell := range cells {
			if cell == target {
				results = append(results, Point{Row: row, Col: col})
			}
		}
	}
	return results
}
