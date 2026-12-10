package main

import (
	"strings"

	"github.com/henryiii/aoc2026/internal/aoc"
)

func readRegions(input string) []string {
	var regions []string
	regions = append(regions, "")
	for line := range strings.Lines(strings.TrimSpace(input)) {
		if strings.TrimSpace(line) == "" {
			regions = append(regions, "")
		} else {
			regions[len(regions)-1] += line
		}
	}
	return regions
}

func findMinMoves(grid aoc.Grid, start aoc.Point, ends []aoc.Point) int {
	costs := map[aoc.Point]int{}
	costs[start] = 0
	queue := []aoc.Point{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, neighbor := range grid.Neighbors(current) {
			if neighbor == start || costs[neighbor] != 0 {
				continue
			}
			if cell, ok := grid.At(neighbor); !ok || cell == '#' {
				continue
			}
			if _, ok := costs[neighbor]; !ok {
				costs[neighbor] = costs[current] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	minCost := -1
	for _, end := range ends {
		if c, ok := costs[end]; ok {
			if minCost == -1 || c < minCost {
				minCost = c
			}
		}
	}
	return minCost
}

func computeMinMoves(grid aoc.Grid) int {
	starts := grid.FindAll('@')
	ends := grid.FindAll('S')
	cost := 0
	for _, start := range starts {
		cost += findMinMoves(grid, start, ends)
	}
	return cost
}

func solve(input string) (int, int, error) {
	regions := readRegions(input)
	minMoves := 1
	for _, region := range regions {
		grid := aoc.ParseGrid(region)
		minMoves *= computeMinMoves(grid)
	}
	return minMoves, 0, nil
}
