package main

import (
	"regexp"
	"strconv"
	"strings"
)

type Node interface {
	Position(map[string]Node) (int, int)
}

type FixedNode struct {
	position [2]int
}

func (n FixedNode) Position(map[string]Node) (int, int) {
	return n.position[0], n.position[1]
}

type RelativeNode struct {
	offset    [2]int
	reference string
}

func (n RelativeNode) Position(nodes map[string]Node) (int, int) {
	refNode, ok := nodes[n.reference]
	if !ok {
		panic("reference node " + n.reference + " not found")
	}
	refX, refY := refNode.Position(nodes)
	return refX + n.offset[0], refY + n.offset[1]
}

type MiddleNode struct {
	referenceA string
	referenceB string
}

func (n MiddleNode) Position(nodes map[string]Node) (int, int) {
	nodeA, okA := nodes[n.referenceA]
	nodeB, okB := nodes[n.referenceB]
	if !okA || !okB {
		panic("reference nodes not found")
	}
	xA, yA := nodeA.Position(nodes)
	xB, yB := nodeB.Position(nodes)
	return (xA + xB) / 2, (yA + yB) / 2
}

func parse(input string) map[string]Node {
	nodes := make(map[string]Node)
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.Contains(line, "is at") {
			re := regexp.MustCompile(`^(\w+) is at (\d+),(\d+)$`)
			matches := re.FindStringSubmatch(line)
			if matches == nil {
				panic("invalid abs line: " + line)
			}
			name := matches[1]
			x, _ := strconv.Atoi(matches[2])
			y, _ := strconv.Atoi(matches[3])
			nodes[name] = FixedNode{position: [2]int{x, y}}
		} else if strings.Contains(line, "is between") {
			re := regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)
			matches := re.FindStringSubmatch(line)
			if matches == nil {
				panic("invalid middle line: " + line)
			}
			name := matches[1]
			refA := matches[2]
			refB := matches[3]
			nodes[name] = MiddleNode{referenceA: refA, referenceB: refB}
		} else {
			re := regexp.MustCompile(`^(\w+) is ([+\-]\d+),([+\-]\d+) from (\w+)$`)
			matches := re.FindStringSubmatch(line)
			if matches == nil {
				panic("invalid line: " + line)
			}
			name := matches[1]
			offsetX, _ := strconv.Atoi(matches[2])
			offsetY, _ := strconv.Atoi(matches[3])
			ref := matches[4]
			nodes[name] = RelativeNode{offset: [2]int{offsetX, offsetY}, reference: ref}
		}
	}
	return nodes
}

func solve(input string) (string, int, error) {
	nodes := parse(input)
	shovel := nodes["SHOVEL"]
	if shovel == nil {
		panic("shovel node not found")
	}
	shovelX, shovelY := shovel.Position(nodes)
	shovelPos := strconv.Itoa(shovelX) + "," + strconv.Itoa(shovelY)

	return shovelPos, 0, nil
}
