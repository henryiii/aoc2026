package main

import (
	"fmt"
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

func solveB(input string) (int, error) {
	locations, err := colorIndices(strings.TrimSpace(input))
	if err != nil {
		return 0, err
	}
	last := 6 // red
	for _, val := range locations {
		// filter 0, doesn't update since it's red
		if val != 0 && val < last {
			last = val
		}
	}
	return 6*(len(locations)-1) + last, nil
}
