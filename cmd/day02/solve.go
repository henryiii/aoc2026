package main

import (
	"fmt"
	"slices"
	"strings"
)

// Each color's position is its distance from the starting red.
const colors = "oygbvr"

func colorPositions(s string) ([]int, error) {
	positions := make([]int, 0, len(s))
	for _, ch := range s {
		index := strings.IndexRune(colors, ch)
		if index < 0 {
			return nil, fmt.Errorf("unknown color %q", ch)
		}
		positions = append(positions, index+1)
	}
	return positions, nil
}

func routeDistance(positions []int) int {
	distance := 0
	previous := len(colors) // red
	for _, position := range positions {
		step := position - previous
		if step <= 0 {
			step += len(colors)
		}
		distance += step
		previous = position
	}
	return distance
}

func solve(input string) (int, int, error) {
	positions, err := colorPositions(strings.TrimSpace(input))
	if err != nil {
		return 0, 0, err
	}
	if len(positions) == 0 {
		return 0, 0, nil
	}
	fullTurns := len(positions) - 1
	return routeDistance(positions), fullTurns*len(colors) + slices.Min(positions), nil
}
