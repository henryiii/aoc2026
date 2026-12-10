package main

import "testing"

const inp1 = `
...#..
......
F...F.
L..7..
......
...#..
`

const inp2 = `
..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........
`

const wantA1 = 290521
const wantB1 = 662985
const wantA2 = 1853455
const wantB2 = 2663193

func TestSolve1(t *testing.T) {
	gotA, gotB, err := solve(inp1)
	if err != nil {
		t.Fatalf("solve: %v", err)
	}
	if gotA != wantA1 {
		t.Errorf("solveA = %d, expected %d", gotA, wantA1)
	}
	if gotB != wantB1 {
		t.Errorf("solveB = %d, expected %d", gotB, wantB1)
	}
}

func TestSolve2(t *testing.T) {
	gotA, gotB, err := solve(inp2)
	if err != nil {
		t.Fatalf("solve: %v", err)
	}
	if gotA != wantA2 {
		t.Errorf("solveA = %d, expected %d", gotA, wantA2)
	}
	if gotB != wantB2 {
		t.Errorf("solveB = %d, expected %d", gotB, wantB2)
	}
}

func TestCost(t *testing.T) {
	input := `
F-7
|#|
L-J`
	grid := parseInput(input)
	cost := computeCost(grid)
	if cost != 50104 {
		t.Errorf("computeCost = %d, expected 50104", cost)
	}
}

func TestFullSolve(t *testing.T) {
	input := inp1
	grid := parseInput(input)
	fullySolvedGrid, _ := fullySolve(grid)
	gotB := computeCost(fullySolvedGrid)
	t.Logf("fully solved grid:\n%s", pipeGrid(fullySolvedGrid))
	if gotB != wantB1 {
		t.Errorf("solveB = %d, expected %d", gotB, wantB1)
	}
}
