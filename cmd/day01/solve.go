package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Convert a list of strings to a list of integers
func parseInts(lines []string) ([]int, error) {
	numbers := make([]int, len(lines))

	for i, line := range lines {
		n, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		numbers[i] = n
	}

	return numbers, nil
}

func solveA(input string) (int, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	ints, err := parseInts(lines)
	if err != nil {
		return 0, err
	}
	// Starts at 0
	counts := make(map[int]int)

	for _, value := range ints {
		counts[value]++
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		if order := cmp.Compare(counts[b], counts[a]); order != 0 {
			return order
		}
		return cmp.Compare(a, b)
	})

	prod := 1
	for _, key := range keys[:3] {
		prod *= key
	}

	return prod, nil
}

func solveB(input string) (int, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	ints, err := parseInts(lines)
	if err != nil {
		return 0, err
	}
	// Starts at 0
	counts := make(map[int]int)

	for _, value := range ints {
		counts[value]++
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		if order := cmp.Compare(counts[b], counts[a]); order != 0 {
			return order
		}
		return cmp.Compare(a, b)
	})

	prod := 1
	for _, key := range keys[len(keys)-3:] {
		prod *= key
	}

	return prod, nil
}
