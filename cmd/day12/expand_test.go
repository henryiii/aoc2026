package main

import (
	"fmt"
	"testing"

	"github.com/henryiii/aoc2026/internal/aoc"
)

// expand returns the full open/wall grid of room name at the given level.
// Level 0 is the Mundane grid; level k places the level k-1 grid of each
// Recursive cell in the position of that cell. The size grows exponentially
// with the level, thus this is only for small levels.
func expand(rooms map[byte]Room, name byte, level int) aoc.Grid[bool] {
	room := rooms[name]
	if level == 0 {
		return room.Mundane
	}
	var out aoc.Grid[bool]
	for p, c := range room.Recursive.All() {
		sub := expand(rooms, c, level-1)
		if out == nil {
			n := len(room.Recursive) * len(sub)
			out = aoc.NewGrid[bool](n, n)
		}
		for r, row := range sub {
			copy(out[p.Row*len(sub)+r][p.Col*len(sub):], row)
		}
	}
	return out
}

func TestExpandSize(t *testing.T) {
	g := expand(parseLines(inp), 'T', 2)
	if len(g) != 125 || len(g[0]) != 125 {
		t.Fatalf("level 2 size = %dx%d, want 125x125", len(g), len(g[0]))
	}
}

// summaries must match brute force: costs on the fully expanded grid.
func TestSummariesMatchExpand(t *testing.T) {
	rooms := parseLines(inp)
	for level := range 4 {
		sums := summaries(rooms, level)
		for name := range rooms {
			t.Run(fmt.Sprintf("%c/%d", name, level), func(t *testing.T) {
				if got, want := sums[name], costs(expand(rooms, name, level)); got != want {
					t.Errorf("summaries: %v, expand: %v", got, want)
				}
			})
		}
	}
}

func TestSummariesT(t *testing.T) {
	rooms := parseLines(inp)
	for level, want := range []int{7, 41, 223} {
		got := summaries(rooms, level)['T']
		if got[3][1] != want || got[1][3] != want {
			t.Errorf("level %d: left-right = %d, want %d", level, got[3][1], want)
		}
	}
}
