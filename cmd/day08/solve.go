package main

import (
	"fmt"
	"slices"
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

func reverseString(s string) string {
	runes := []byte(s)
	slices.Reverse(runes)
	return string(runes)
}

func extendSeed(seed string, start, length int) string {
	i := 0
	for len(seed) < start+length {
		seed += reverseString(seed[i : i+(i+1)])
		i++
	}
	return seed[start-1 : start+length-1]
}

func blockContaining(offset int) int {
	block := 0
	for offset >= block+1 {
		offset -= block + 1
		block++
	}
	return block
}

func computeSeed(seed string, start, length int) string {
	// Compute the seed analytically
	finalSeed := []byte{}
	for i := range length {
		pos := start - 1 + i
		// We will assume pos is larger than the initial seed length
		for pos >= len(seed) {
			offset := pos - len(seed)
			block := blockContaining(offset)
			blockStart := block * (block + 1) / 2
			withinBlock := offset - blockStart
			pos = 2*block - withinBlock
		}

		finalSeed = append(finalSeed, seed[pos])
	}
	return string(finalSeed)
}

func solve(input string) (string, string, error) {
	seed, start, length := parseInput(input)
	seedA := extendSeed(seed, start, length)
	seedB := computeSeed(seed, start+100000000000000, length)
	return seedA, seedB, nil
}
