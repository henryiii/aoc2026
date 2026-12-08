package main

import "testing"

const inp = `
Seed: abcde
Password start: 60
Password length: 8`

const wantA = "dceacbed"
const wantB = "edebcaac"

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
