package main

import (
	"fmt"
	"strconv"
	"strings"
)

func process(line string) (int, []int) {
	parts := strings.Split(line, "-")
	parts2 := strings.Split(parts[1], ",")

	ends := make([]int, len(parts2))
	start, _ := strconv.Atoi(parts[0])
	for i, p := range parts2 {
		ends[i], _ = strconv.Atoi(p)
	}
	return start, ends
}

func makeConnections(input string) map[int][]int {
	connections := make(map[int][]int)
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		start, ends := process(line)
		for _, end := range ends {
			connections[start] = append(connections[start], end)
			connections[end] = append(connections[end], start)
		}
	}
	return connections
}

func getCorners(connections map[int][]int) map[int]bool {
	corners := make(map[int]bool)
	for node, neighbors := range connections {
		if len(neighbors) == 2 {
			corners[node] = true
		}
	}
	return corners
}

func grow(connections map[int][]int, init map[int]bool) map[int]bool {
	grown := make(map[int]bool)
	for node := range init {
		grown[node] = true
	}
	for node := range init {
		for _, neighbor := range connections[node] {
			grown[neighbor] = true
		}
	}
	return grown
}

func invert(universe map[int][]int, input map[int]bool) map[int]bool {
	inverted := make(map[int]bool)
	for node := range universe {
		if !input[node] {
			inverted[node] = true
		}
	}
	return inverted
}

func solve(input string) (int, int, error) {
	connections := makeConnections(input)
	corners := getCorners(connections)
	for len(invert(connections, corners)) > 1 {
		corners = grow(connections, corners)
	}
	ans := invert(connections, corners)
	if len(ans) != 1 {
		return 0, 0, fmt.Errorf("unexpected number of remaining nodes: %d", len(ans))
	}
	for node := range ans {
		return node, 0, nil
	}
	return 0, 0, fmt.Errorf("no remaining nodes found")
}
