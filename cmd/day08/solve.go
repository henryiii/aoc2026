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
	runes := []rune(s)
	slices.Reverse(runes)
	return string(runes)
}

func extendSeed(seed string, start, length int) string {
	size := 1
	i := 0
	for len(seed) < start+length {
		seed += reverseString(seed[i : i+size])
		i++
		size++
	}
	return seed
}

func solve(input string) (string, int, error) {
	seed, start, length := parseInput(input)
	extend := extendSeed(seed, start, length)
	return extend[start-1 : start+length-1], 0, nil
}
