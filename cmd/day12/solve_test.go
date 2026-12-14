package main

import "testing"

const inp = `
Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##`

const wantA = 19472200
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
