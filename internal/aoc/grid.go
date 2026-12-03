package aoc

import (
	"strings"
)

type Grid [][]byte

type Point struct {
	Row, Col int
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

func (g Grid) InBounds(row, col int) bool {
	return row >= 0 && row < len(g) &&
		col >= 0 && col < len(g[row])
}

func (g Grid) At(row, col int) (byte, bool) {
	if !g.InBounds(row, col) {
		return 0, false
	}
	return g[row][col], true
}

func (g Grid) FindAll(target byte) []Point {
	var results []Point
	for row := 0; row < len(g); row++ {
		for col := 0; col < len(g[row]); col++ {
			if g[row][col] == target {
				results = append(results, Point{Row: row, Col: col})
			}
		}
	}
	return results
}
