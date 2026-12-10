package main

import (
	"github.com/henryiii/aoc2026/internal/aoc"
)

func parseInput(input string) aoc.Grid {
	return aoc.ParseGrid(input)
}

func solveDamaged(grid *aoc.Grid) bool {
	for row := 0; row < len(*grid); row++ {
		for col := 0; col < len((*grid)[0]); col++ {
			if (*grid).AtDefault(row, col, '#') == '.' {
				surrounding := [4]byte{
					(*grid).AtDefault(row-1, col, '#'), // up
					(*grid).AtDefault(row, col+1, '#'), // right
					(*grid).AtDefault(row+1, col, '#'), // down
					(*grid).AtDefault(row, col-1, '#'), // left
				}
				open := [4]bool{
					surrounding[0] == '.' || surrounding[0] == '|' || surrounding[0] == '7' || surrounding[0] == 'F', // up
					surrounding[1] == '.' || surrounding[1] == '-' || surrounding[1] == 'J' || surrounding[1] == '7', // right
					surrounding[2] == '.' || surrounding[2] == '|' || surrounding[2] == 'L' || surrounding[2] == 'J', // down
					surrounding[3] == '.' || surrounding[3] == '-' || surrounding[3] == 'F' || surrounding[3] == 'L', // left
				}

				var required [4]bool
				requiredCount := 0

				for dir, neighbor := range surrounding {
					if open[dir] && neighbor != '.' {
						required[dir] = true
						requiredCount++
					}
				}

				if requiredCount > 2 {
					continue // No connector can satisfy three or more required directions.
				}
				if requiredCount == 2 {
					open = required // Both openings are already determined.
				}

				if open[0] && !open[1] && open[2] && !open[3] {
					(*grid)[row][col] = '|'
					return true
				}
				if !open[0] && open[1] && !open[2] && open[3] {
					(*grid)[row][col] = '-'
					return true
				}
				if open[0] && open[1] && !open[2] && !open[3] {
					(*grid)[row][col] = 'L'
					return true
				}
				if !open[0] && open[1] && open[2] && !open[3] {
					(*grid)[row][col] = 'F'
					return true
				}
				if !open[0] && !open[1] && open[2] && open[3] {
					(*grid)[row][col] = '7'
					return true
				}
				if open[0] && !open[1] && !open[2] && open[3] {
					(*grid)[row][col] = 'J'
					return true
				}
			}
		}
	}
	return false
}

func cellCost(c byte) int {
	switch c {
	case '|':
		return 2
	case '-':
		return 3
	case 'F':
		return 5
	case '7':
		return 7
	case 'L':
		return 11
	case 'J':
		return 13
	default:
		return 0
	}
}

func computeCost(grid aoc.Grid) int {
	cost := 0
	for y := range grid {
		for x := range grid[0] {
			posFactor := 1 + y + 1000*x
			cost += cellCost(grid[y][x]) * posFactor
		}
	}
	return cost
}

func solve(input string) (int, int, error) {
	grid := parseInput(input)
	for solveDamaged(&grid) {
	}
	cost := computeCost(grid)
	return cost, 0, nil
}
