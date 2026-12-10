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
func minMoves(grid aoc.Grid) int {
	dist := distances(grid, grid.FindAll('S'))
	total := 0
	for _, robot := range grid.FindAll('@') {
		d, ok := dist[robot]
		if !ok {
			panic(fmt.Sprintf("robot at %v cannot reach a shelter", robot))
		}
		total += d
	}
	return total
}

func step(grid aoc.Grid, robots []aoc.Point, dir aoc.Point) []aoc.Point {
	newPositions := make([]aoc.Point, len(robots))
	for i, r := range robots {
		newR := r.Add(dir)
		if b, ok := grid.At(newR); !ok || b == '#' {
			newR = r
		}
		newPositions[i] = newR
	}
	return newPositions
}

func maxDist(dist map[aoc.Point]int, robots []aoc.Point) int {
	best := 0
	for _, r := range robots {
		d, ok := dist[r]
		if !ok {
			panic(fmt.Sprintf("robot at %v cannot reach a shelter", r))
		}
		best = max(best, d)
	}
	return best
}

func inSyncMoves(grid aoc.Grid) int {
	robots := grid.FindAll('@')
	dist := distances(grid, grid.FindAll('S'))
	w := len(grid[0])
	key := func(rs []aoc.Point) string {
		b := make([]byte, 0, 2*len(rs))
		for _, p := range rs {
			i := p.Row*w + p.Col
			b = append(b, byte(i), byte(i>>8))
		}
		return string(b)
	}
	type node struct {
		robots []aoc.Point
		moves  int
	}
	best := map[string]int{key(robots): 0}
	// Buckets keyed on moves + maxDist; that sum never decreases.
	buckets := map[int][]node{maxDist(dist, robots): {{robots, 0}}}
	for f := 0; ; f++ {
		for len(buckets[f]) > 0 {
			n := buckets[f][len(buckets[f])-1]
			buckets[f] = buckets[f][:len(buckets[f])-1]
			if best[key(n.robots)] < n.moves {
				continue
			}
			if f == n.moves {
				return n.moves
			}
			for _, dir := range aoc.Dirs4 {
				next := step(grid, n.robots, dir)
				k := key(next)
				if m, ok := best[k]; ok && m <= n.moves+1 {
					continue
				}
				best[k] = n.moves + 1
				nf := n.moves + 1 + maxDist(dist, next)
				buckets[nf] = append(buckets[nf], node{next, n.moves + 1})
			}
		}
	}
}

func solve(input string) (int, int, error) {
	product := 1
	syncProduct := 1

	for region := range strings.SplitSeq(strings.TrimSpace(input), "\n\n") {
		grid := aoc.ParseGrid(region)
		product *= minMoves(grid)
		syncProduct *= inSyncMoves(grid)
	}
	return product, syncProduct, nil
}
