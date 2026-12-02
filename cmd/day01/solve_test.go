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

func TestSolveA(t *testing.T) {
	const want = 186276
	got, err := solveA(inp)
	if err != nil {
		t.Fatalf("solveA: %v", err)
	}
	if got != want {
		t.Errorf("solveA = %d, expected %d", got, want)
	}
}

func TestSolveB(t *testing.T) {
	const want = 193050
	got, err := solveB(inp)
	if err != nil {
		t.Fatalf("solveB: %v", err)
	}
	if got != want {
		t.Errorf("solveB = %d, expected %d", got, want)
	}
}
