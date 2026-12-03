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
			side := topRight.Sub(topLeft)
			down := side.Perp()
			if pointSet[topLeft.Add(down)] && pointSet[topRight.Add(down)] {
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
			d := q.Sub(p)
			for _, sign := range []int{-1, 1} {
				perp := d.Perp().Scale(sign)
				if pointSet[p.Add(perp)] && pointSet[q.Add(perp)] {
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
