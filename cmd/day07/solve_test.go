package main

import "testing"

const inp = `
A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B
X is +2,-3 from MISSING
LANDMARK is +2,-3 from MISSING
MID is between A and UNKNOWN
MID is between UNKNOWN and LANDMARK`

const wantA = "10185,13797"
const wantB = "10606,13707"

func TestSolve(t *testing.T) {
	gotA, gotB, err := solve(inp)
	if err != nil {
		t.Fatalf("solve: %v", err)
	}
	if gotA != wantA {
		t.Errorf("solveA = %s, expected %s", gotA, wantA)
	}
	if gotB != wantB {
		t.Errorf("solveB = %s, expected %s", gotB, wantB)
	}
}
