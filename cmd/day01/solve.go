package main

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Make a map of IDs to counts
func makeCounts(input string) (map[int]int, error) {
	counts := make(map[int]int)
	for line := range strings.Lines(input) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		value, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return nil, err
		}
		counts[value]++
	}
	return counts, nil
}

// Sorted keys by value
func sortedKeysByValue(counts map[int]int) []int {
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		if order := cmp.Compare(counts[b], counts[a]); order != 0 {
			return order
		}
		return cmp.Compare(a, b)
	})
	return keys
}

func solveA(input string) (int, error) {
	counts, err := makeCounts(input)
	if err != nil {
		return 0, err
	}
	keys := sortedKeysByValue(counts)
	prod := 1
	for _, key := range keys[:3] {
		prod *= key
	}

	return prod, nil
}

func solveB(input string) (int, error) {
	counts, err := makeCounts(input)
	if err != nil {
		return 0, err
	}
	keys := sortedKeysByValue(counts)
	prod := 1
	for _, key := range keys[len(keys)-3:] {
		prod *= key
	}

	return prod, nil
}
