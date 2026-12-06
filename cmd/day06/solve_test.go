package main

import (
	"testing"

	"github.com/henryiii/aoc2026/internal/aoc"
)

const inp = `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`

const wantA = 6
const wantB = "12,22"

func TestSolve(t *testing.T) {
	gotA, gotB, err := solve(inp, 7, [3]aoc.Point{
		{Row: 11, Col: 20},
		{Row: 10, Col: 22},
		{Row: 12, Col: 20},
	})
	if err != nil {
		t.Fatalf("solve: %v", err)
	}
	if gotA != wantA {
		t.Errorf("solveA = %d, expected %d", gotA, wantA)
	}
	if gotB != wantB {
		t.Errorf("solveB = %s, expected %s", gotB, wantB)
	}
}
