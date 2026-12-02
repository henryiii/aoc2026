package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

const colors = "roygbv"

func colorIndices(s string) ([]int, error) {
	indices := make(map[rune]int, len(colors))
	for i, ch := range colors {
		indices[ch] = i
	}
	result := make([]int, 0, len(s))
	for _, ch := range s {
		index, ok := indices[ch]
		if !ok {
			return nil, fmt.Errorf("unknown color %q", ch)
		}
		result = append(result, index)
	}
	return result, nil
}

func computeDistance(locs []int) int {
	distance := 0
	prev := 0
	for _, val := range locs {
		newDist := (val - prev) % 6
		if newDist <= 0 {
			newDist += 6
		}
		distance += newDist
		prev = val
	}
	return distance
}

func solveA(input string) (int, error) {
	locations, err := colorIndices(strings.TrimSpace(input))
	if err != nil {
		return 0, err
	}
	distance := computeDistance(locations)
	return distance, nil
}

func maxDistance(uniqueKeys []int) int {
	keys := slices.Clone(uniqueKeys)
	var best int
	haveBest := false

	var visit func(pos int)
	visit = func(pos int) {
		if pos == len(keys) {
			distance := computeDistance(keys)
			if !haveBest || distance > best {
				best = distance
				haveBest = true
			}
			return
		}

		for i := pos; i < len(keys); i++ {
			keys[pos], keys[i] = keys[i], keys[pos]
			visit(pos + 1)
			keys[pos], keys[i] = keys[i], keys[pos]
		}
	}

	visit(0)
	return best
}

func solveB(input string) (int, error) {
	locations, err := colorIndices(strings.TrimSpace(input))
	if err != nil {
		return 0, err
	}
	counts := make(map[int]int)
	for _, val := range locations {
		counts[val]++
	}
	distance := 0
	for key := range counts {
		distance += 6 * (counts[key] - 1)
	}
	uniqueKeys := slices.Collect(maps.Keys(counts))
	distance += maxDistance(uniqueKeys)
	return distance, nil
}
