package main

import "github.com/henryiii/aoc2026/internal/aoc"

func findSquares(locations []aoc.Point) int {
	pointSet := make(map[aoc.Point]struct{})
	for _, p := range locations {
		pointSet[p] = struct{}{}
	}
	total := 0
	for i, topLeft := range locations {
		for j := i + 1; j < len(locations); j++ {
			topRight := locations[j]
			// Order matters
			if topRight.Row != topLeft.Row {
				continue
			}
			side := topRight.Col - topLeft.Col
			bottomLeft := aoc.Point{Row: topLeft.Row + side, Col: topLeft.Col}
			bottomRight := aoc.Point{Row: topLeft.Row + side, Col: topRight.Col}
			if _, ok := pointSet[bottomLeft]; ok {
				if _, ok := pointSet[bottomRight]; ok {
					total++
				}
			}
		}
	}
	return total
}

func findRotSquares(locations []aoc.Point) int {
	pointSet := make(map[aoc.Point]struct{})
	for _, p := range locations {
		pointSet[p] = struct{}{}
	}
	total := 0
	for i, p := range locations {
		for _, q := range locations[i+1:] {
			dr, dc := q.Row-p.Row, q.Col-p.Col
			for _, sign := range []int{-1, 1} {
				r := aoc.Point{Row: p.Row - sign*dc, Col: p.Col + sign*dr}
				s := aoc.Point{Row: q.Row - sign*dc, Col: q.Col + sign*dr}
				if _, ok := pointSet[r]; ok {
					if _, ok := pointSet[s]; ok {
						total++
					}
				}
			}
		}
	}
	total /= 4
	return total
}

func solve(input string) (int, int, error) {
	grid := aoc.ParseGrid(input)
	locations := grid.FindAll('#')
	totalSquares := findSquares(locations)
	totalRotSquares := findRotSquares(locations)

	return totalSquares, totalRotSquares, nil
}
