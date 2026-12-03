package main

import "testing"

const wantB = 0

func TestSolve(t *testing.T) {
	inpA := map[string]int{`
	#...#
	.....
	.....
	.....
	#...#
	`: 1,
		`
	.#..#
	.....
	.....
	.#..#
	.....`: 1,
		`
	.....
	.....
	.##..
	.##..
	.....`: 1,
		`
	#.###
	.##.#
	##.##
	.#.#.
	.##.#`: 1,
		`
	#..#
	.##.
	.##.
	#..#`: 2,
		`
	#...#
	.....
	..#.#
	.....
	#.#.#`: 2,
		`
	#...#..
	.......
	..#...#
	.......
	#...#..
	.......
	..#...#`: 2,
		`
	.##..
	.##.#
	.....
	#.##.
	..##.`: 2,
		`
	#.#.#
	.....
	#.#.#
	.....
	#.#.#`: 5,
		`
	#####
	#####
	#####
	#####
	#####`: 30,
	}

	for inp, wantA := range inpA {
		gotA, gotB, err := solve(inp)
		if err != nil {
			t.Fatalf("solve: %v", err)
		}
		if gotA != wantA {
			t.Errorf("%s\nsolveA = %d, expected %d", inp, gotA, wantA)
		}
		if gotB != 0 {
			t.Errorf("solveB = %d, expected %d", gotB, wantB)
		}
	}
}
