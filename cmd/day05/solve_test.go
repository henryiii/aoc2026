package main

import "testing"

const inp = "[9] [*9] [/2] [1->9] [oct] [bksp]"

const wantA = 4268
const wantB = 35332647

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

func TestOctCompute(t *testing.T) {
	op := Oct{}
	input := 123
	want := 173
	got := op.Compute(input)
	if got != want {
		t.Errorf("op.Compute(%d) = %d, expected %d", input, got, want)
	}

	again := 255
	got2 := op.Compute(got)
	if got2 != again {
		t.Errorf("op.Compute(%d) = %d, expected %d", got, got2, again)
	}
}

func TestReplaceCompute(t *testing.T) {
	op := Replace{A: 1, B: 9}
	input := 123
	want := 923
	got := op.Compute(input)
	if got != want {
		t.Errorf("op.Compute(%d) = %d, expected %d", input, got, want)
	}
}
