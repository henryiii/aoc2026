package main

import (
	"fmt"
	"sort"
	"strings"
)

func parseInput(input string) (string, int, int) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	seed := strings.TrimPrefix(lines[0], "Seed: ")
	start := 0
	length := 0
	fmt.Sscanf(lines[1], "Password start: %d", &start)
	fmt.Sscanf(lines[2], "Password length: %d", &length)
	return seed, start, length
}

func sourceIndex(offset int) int {
	// Find the first block whose successor starts after offset.
	block := sort.Search(offset, func(block int) bool {
		next := uint64(block) + 1
		// Compare next*(next+1)/2 > offset without overflowing.
		return next > 2*uint64(offset)/(next+1)
	})
	blockStart := int(uint64(block) * (uint64(block) + 1) / 2)
	// Block b copies source indices 2*b down to b.
	return 2*block - (offset - blockStart)
}

func password(seed string, start, length int) string {
	result := make([]byte, length)
	for i := range result {
		pos := start - 1 + i
		for pos >= len(seed) {
			pos = sourceIndex(pos - len(seed))
		}
		result[i] = seed[pos]
	}
	return string(result)
}

func solve(input string) (string, string, error) {
	seed, start, length := parseInput(input)
	return password(seed, start, length), password(seed, start+100_000_000_000_000, length), nil
}
