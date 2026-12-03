package main

import "github.com/henryiii/aoc2026/internal/aoc"

// findSquares expects locations in row-major order.
func findSquares(locations []aoc.Point, pointSet map[aoc.Point]bool) int {
	total := 0
	for i, topLeft := range locations {
		for _, topRight := range locations[i+1:] {
			if topRight.Row != topLeft.Row {
				continue
			}
			side := topRight.Col - topLeft.Col
			bottomLeft := aoc.Point{Row: topLeft.Row + side, Col: topLeft.Col}
			bottomRight := aoc.Point{Row: topLeft.Row + side, Col: topRight.Col}
			if pointSet[bottomLeft] && pointSet[bottomRight] {
				total++
			}
		}
	}
	return total
}

func findRotSquares(locations []aoc.Point, pointSet map[aoc.Point]bool) int {
	total := 0
	for i, p := range locations {
		for _, q := range locations[i+1:] {
			dr, dc := q.Row-p.Row, q.Col-p.Col
			for _, sign := range []int{-1, 1} {
				r := aoc.Point{Row: p.Row - sign*dc, Col: p.Col + sign*dr}
				s := aoc.Point{Row: q.Row - sign*dc, Col: q.Col + sign*dr}
				if pointSet[r] && pointSet[s] {
					total++
				}
			}
		}
	}
	// Each square is counted once per side.
	return total / 4
}

func solve(input string) (int, int, error) {
	grid := aoc.ParseGrid(input)
	locations := grid.FindAll('#')
	pointSet := make(map[aoc.Point]bool, len(locations))
	for _, p := range locations {
		pointSet[p] = true
	}
	return findSquares(locations, pointSet), findRotSquares(locations, pointSet), nil
}
