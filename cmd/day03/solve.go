package main

import "github.com/henryiii/aoc2026/internal/aoc"

func solve(input string) (int, int, error) {
	grid := aoc.ParseGrid(input)
	locations := grid.FindAll('#')
	total := 0
	for i, topLeft := range locations {
		for j := i + 1; j < len(locations); j++ {
			topRight := locations[j]
			if topRight[0] != topLeft[0] {
				continue
			}
			side := topRight[1] - topLeft[1]
			for k := j + 1; k < len(locations); k++ {
				bottomLeft := locations[k]
				if bottomLeft[1] != topLeft[1] || bottomLeft[0] != topLeft[0]+side {
					continue
				}
				for l := k + 1; l < len(locations); l++ {
					bottomRight := locations[l]
					if bottomRight[0] != bottomLeft[0] || bottomRight[1] != topRight[1] {
						continue
					}
					total++
				}
			}
		}
	}

	return total, 0, nil
}
