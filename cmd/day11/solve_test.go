package main

import (
	"fmt"
	"slices"
	"strings"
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

func TestSolveLargeRange(t *testing.T) {
	commands := make([]string, 30)
	first := 2026
	for i := len(commands) - 1; i >= 0; i-- {
		commands[i] = fmt.Sprintf("acc = %d - acc if acc < %d", 2*first-1, first)
		first -= 2026 - first + 1
	}
	_, got, err := solve(strings.Join(commands, "\n"))
	if err != nil {
		t.Fatalf("solve: %v", err)
	}
	if want := 1 << len(commands); got != want {
		t.Errorf("solveB = %d, expected %d", got, want)
	}
}

func TestReverse(t *testing.T) {
	line := "acc = acc + 48 if acc < 2000"
	cmd := parseSingle(line)
	reverse := cmd.Reverse([]interval{{2026, 2026}})
	want := []interval{{2026 - 48, 2026 - 48}, {2026, 2026}}
	if !slices.Equal(reverse, want) {
		t.Errorf("reverse(2026) = %v, expected %v", reverse, want)
	}
}

func TestReverse2(t *testing.T) {
	line := "acc = 3000 - acc if acc < 2000"
	cmd := parseSingle(line)
	reverse := cmd.Reverse([]interval{{2026, 2026}})
	want := []interval{{3000 - 2026, 3000 - 2026}, {2026, 2026}}
	if !slices.Equal(reverse, want) {
		t.Errorf("reverse(2026) = %v, expected %v", reverse, want)
	}
}

func TestReverseConditional(t *testing.T) {
	cmd := parseSingle("acc = acc + 48 if acc < 2000")
	for _, tc := range []struct {
		output int
		want   []interval
	}{
		{1999, []interval{{1951, 1951}}},
		{2000, []interval{{1952, 1952}, {2000, 2000}}},
		{2048, []interval{{2048, 2048}}},
	} {
		reverse := cmd.Reverse([]interval{{tc.output, tc.output}})
		if !slices.Equal(reverse, tc.want) {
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
