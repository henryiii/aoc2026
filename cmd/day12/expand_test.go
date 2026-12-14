package main

import (
	"fmt"
	"testing"

	"github.com/henryiii/aoc2026/internal/aoc"
)

func TestExpand(t *testing.T) {
	rooms := parseLines(inp)
	for name, room := range rooms {
		if got := expand(rooms, name, 0); got.String() != room.Mundane.String() {
			t.Errorf("level 0 of %c differs from Mundane", name)
		}
	}
	g := expand(rooms, 'T', 2)
	if len(g) != 125 || len(g[0]) != 125 {
		t.Fatalf("level 2 size = %dx%d, want 125x125", len(g), len(g[0]))
	}
	// The top-left 5x5 block of level 1 is the Mundane grid of the top-left child.
	l1 := expand(rooms, 'T', 1)
	child := rooms['T'].Recursive[0][0]
	for r := range 5 {
		if fmt.Sprint(l1[r][:5]) != fmt.Sprint(rooms[child].Mundane[r]) {
			t.Errorf("level 1 row %d: got %v, want %v", r, l1[r][:5], rooms[child].Mundane[r])
		}
	}
}

func TestExpandedCosts(t *testing.T) {
	rooms := parseLines(inp)
	tests := []struct {
		name  byte
		level int
		want  int // left-to-right cost through the center doors; 0 if unreachable
	}{
		{'T', 0, 6},
		{'T', 1, 40},
		{'T', 2, 222},
		{'t', 1, 0},
		{'9', 1, 0},
		{'2', 1, 0},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%c/%d", tt.name, tt.level), func(t *testing.T) {
			cost := expandedCosts(expand(rooms, tt.name, tt.level))
			mid := len(cost) / 2
			for p, v := range cost.All() {
				want := 0
				if p.Row == mid && p.Col == mid {
					want = tt.want
				}
				if v != want {
					t.Errorf("cost%v = %d, want %d", p, v, want)
				}
			}
		})
	}
}

// At level 0, expandedCosts counts steps; costs adds 1 for the door cell.
func TestExpandedCostsMatchesCosts(t *testing.T) {
	rooms := parseLines(inp)
	for name, room := range rooms {
		got := expandedCosts(room.Mundane).Get(aoc.Point{})
		want := max(costs(room).Get(aoc.Point{Row: 3, Col: 1})-1, 0)
		if got != want {
			t.Errorf("room %c: expandedCosts = %d, costs-1 = %d", name, got, want)
		}
	}
}

func summaryNoMemo(rooms map[byte]Room, name byte, level int) aoc.Grid[int] {
	if level == 0 {
		return costs(rooms[name])
	}
	return compose(rooms[name].Recursive, func(c byte) aoc.Grid[int] {
		return summaryNoMemo(rooms, c, level-1)
	})
}

// compose must match brute force: costs on the fully expanded grid.
func TestComposeMatchesExpand(t *testing.T) {
	rooms := parseLines(inp)
	for level := 1; level <= 3; level++ {
		for name := range rooms {
			t.Run(fmt.Sprintf("%c/%d", name, level), func(t *testing.T) {
				got := summaryNoMemo(rooms, name, level)
				want := costs(Room{Mundane: expand(rooms, name, level)})
				if got.String() != want.String() {
					t.Errorf("compose:\n%vexpand:\n%v", got, want)
				}
			})
		}
	}
}

func TestComposeT(t *testing.T) {
	rooms := parseLines(inp)
	left, right := aoc.Point{Row: 3, Col: 1}, aoc.Point{Row: 1, Col: 3}
	for level, want := range []int{7, 41, 223} {
		got := summaryNoMemo(rooms, 'T', level)
		if got.Get(left) != want || got.Get(right) != want {
			t.Errorf("level %d: left-right = %d, want %d", level, got.Get(left), want)
		}
	}
}

func TestSummaryMatchesNoMemo(t *testing.T) {
	rooms := parseLines(inp)
	s := newSolver(rooms)
	for level := range 4 {
		for name := range rooms {
			got, want := s.summary(name, level), summaryNoMemo(rooms, name, level)
			if got.String() != want.String() {
				t.Errorf("%c/%d: summary:\n%vwant:\n%v", name, level, got, want)
			}
		}
	}
}
