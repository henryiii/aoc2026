package main

import "testing"

const inp = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

func TestSolve(t *testing.T) {
	const wantA = 186276
	const wantB = 193050
	gotA, gotB, err := solve(inp)
	if err != nil {
		t.Fatalf("solve: %v", err)
	}
	if gotA != wantA {
		t.Errorf("solveA = %d, expected %d", gotA, wantA)
	}
	if gotB != wantB {
		t.Errorf("solveB = %d, expected %d", gotB, wantB)
	}
}
