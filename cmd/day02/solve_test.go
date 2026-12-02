package main

import "testing"

func TestSolveA(t *testing.T) {
	cases := map[string]int{
		"":       0,
		"rr":     12,
		"obbvb":  16,
		"roygbv": 11,
		"vbgyor": 30,
		"vvvvvv": 35,
	}
	for inp, want := range cases {
		t.Run(inp, func(t *testing.T) {
			got, _, err := solve(inp)
			if err != nil {
				t.Fatalf("solveA: %v", err)
			}
			if got != want {
				t.Errorf("solveA = %d, expected %d", got, want)
			}
		})
	}
}

func TestSolveB(t *testing.T) {
	cases := map[string]int{
		"":                   0,
		"rr":                 12,
		"rybryb":             32,
		"vrvbvg":             33,
		"groovyyoyo":         55,
		"roygbvroygbvroygbv": 103,
	}
	for inp, want := range cases {
		t.Run(inp, func(t *testing.T) {
			_, got, err := solve(inp)
			if err != nil {
				t.Fatalf("solveB: %v", err)
			}
			if got != want {
				t.Errorf("solveB = %d, expected %d", got, want)
			}
		})
	}

}
