package aoc

import (
	"strings"
)

type Grid [][]byte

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

func (g Grid) FindAll(target byte) [][2]int {
	var results [][2]int
	for row := 0; row < len(g); row++ {
		for col := 0; col < len(g[row]); col++ {
			if g[row][col] == target {
				results = append(results, [2]int{row, col})
			}
		}
	}
	return results
}
