package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/henryiii/aoc2026/internal/aoc"
)

// distances returns the steps from the nearest source to each reachable cell.
func distances(grid aoc.Grid, sources []aoc.Point) map[aoc.Point]int {
	dist := make(map[aoc.Point]int)
	for _, s := range sources {
		dist[s] = 0
	}
	queue := slices.Clone(sources)
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for n := range grid.Neighbors(p) {
			if _, seen := dist[n]; seen || grid[n.Row][n.Col] == '#' {
				continue
			}
			dist[n] = dist[p] + 1
			queue = append(queue, n)
		}
	}
	return dist
}

// minMoves sums the steps from each robot ('@') to its nearest shelter ('S').
// It searches from the shelters, so one search covers every robot.
func minMoves(grid aoc.Grid) (int, error) {
	dist := distances(grid, grid.FindAll('S'))
	total := 0
	for _, robot := range grid.FindAll('@') {
		d, ok := dist[robot]
		if !ok {
			return 0, fmt.Errorf("robot at %v cannot reach a shelter", robot)
		}
		total += d
	}
	return total, nil
}

func solve(input string) (int, int, error) {
	product := 1
	for region := range strings.SplitSeq(strings.TrimSpace(input), "\n\n") {
		moves, err := minMoves(aoc.ParseGrid(region))
		if err != nil {
			return 0, 0, err
		}
		product *= moves
	}
	return product, 0, nil
}
