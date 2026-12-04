package main

import "testing"

const inp = `
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

const wantA = 16
const wantB = 0

func TestSolve(t *testing.T) {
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
