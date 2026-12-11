package main

import (
	"maps"
	"testing"
)

const inp = `
acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`

const wantA = 3545
const wantB = 40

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

func TestReverse(t *testing.T) {
	line := "acc = acc + 48 if acc < 2000"
	cmd := parseSingle(line)
	reverse := map[int]bool{2026: true}
	cmd.Reverse(&reverse)
	want := map[int]bool{2026 - 48: true, 2026: true}
	if !maps.Equal(reverse, want) {
		t.Errorf("reverse(2026) = %v, expected %v", reverse, want)
	}
}

func TestReverse2(t *testing.T) {
	line := "acc = 3000 - acc if acc < 2000"
	cmd := parseSingle(line)
	reverse := map[int]bool{2026: true}
	cmd.Reverse(&reverse)
	want := map[int]bool{3000 - 2026: true, 2026: true}
	if !maps.Equal(reverse, want) {
		t.Errorf("reverse(2026) = %v, expected %v", reverse, want)
	}
}

func TestReverseConditional(t *testing.T) {
	cmd := parseSingle("acc = acc + 48 if acc < 2000")
	for _, tc := range []struct {
		output int
		want   map[int]bool
	}{
		{1999, map[int]bool{1951: true}},
		{2000, map[int]bool{1952: true, 2000: true}},
		{2048, map[int]bool{2048: true}},
	} {
		reverse := map[int]bool{tc.output: true}
		cmd.Reverse(&reverse)
		if !maps.Equal(reverse, tc.want) {
			t.Errorf("reverse(%d) = %v, expected %v", tc.output, reverse, tc.want)
		}
	}
}

func TestForward(t *testing.T) {
	acc := 412
	cmds := parse(inp)
	for _, cmd := range cmds {
		acc = cmd.Apply(acc)
	}
	if acc != 2026 {
		t.Errorf("forward apply = %d, expected %d", acc, 2026)
	}
}
