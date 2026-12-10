package main

import (
	"encoding/binary"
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

// step moves every robot one cell in dir, unless a wall blocks it.
// The border is all wall, so no bounds check is needed.
func step(grid aoc.Grid, robots []aoc.Point, dir aoc.Point) []aoc.Point {
	moved := make([]aoc.Point, len(robots))
	for i, r := range robots {
		if n := r.Add(dir); grid[n.Row][n.Col] != '#' {
			r = n
		}
		moved[i] = r
	}
	return moved
}

// key encodes robots as a string, since slices cannot be map keys.
func key(robots []aoc.Point) string {
	b := make([]byte, 0, 4*len(robots))
	for _, p := range robots {
		b = binary.LittleEndian.AppendUint16(b, uint16(p.Row))
		b = binary.LittleEndian.AppendUint16(b, uint16(p.Col))
	}
	return string(b)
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

// inSyncMoves is an A* search over robot sets. maxDist is the heuristic,
// and each step changes it by at most one, so the total cost never drops.
// That lets buckets indexed by total cost replace a priority queue.
func inSyncMoves(grid aoc.Grid) int {
	type state struct {
		robots []aoc.Point
		moves  int
	}
	dist := distances(grid, grid.FindAll('S'))
	robots := grid.FindAll('@')
	best := map[string]int{key(robots): 0}
	buckets := map[int][]state{maxDist(dist, robots): {{robots, 0}}}
	for cost := 0; ; cost++ {
		for len(buckets[cost]) > 0 {
			bucket := buckets[cost]
			s := bucket[len(bucket)-1]
			buckets[cost] = bucket[:len(bucket)-1]
			if cost == s.moves {
				return s.moves
			}
			if best[key(s.robots)] < s.moves {
				continue // A shorter path to this state was found later.
			}
			for _, dir := range aoc.Dirs4 {
				next := state{step(grid, s.robots, dir), s.moves + 1}
				k := key(next.robots)
				if m, ok := best[k]; ok && m <= next.moves {
					continue
				}
				best[k] = next.moves
				c := next.moves + maxDist(dist, next.robots)
				buckets[c] = append(buckets[c], next)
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
