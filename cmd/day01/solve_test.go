package main

import "testing"

const inp = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`
const ans_a = 186276

func TestSolveA(t *testing.T) {
	res_a, err := solveA(inp)
	if err != nil {
		t.Fatalf("solveA: %v", err)
	}
	if res_a != ans_a {
		t.Errorf("solveA = %d, expected %d", res_a, ans_a)
	}
}
