package aoc

import (
	"fmt"
	"io"
	"os"
)

// Run reads the puzzle input and prints each answer as it is solved.
func Run(solveA, solveB func(string) (int, error)) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input: %v\n", err)
		os.Exit(1)
	}
	input := string(data)
	partA, err := solveA(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "solveA: %v\n", err)
		os.Exit(2)
	}
	fmt.Printf("solveA: %d\n", partA)
	partB, err := solveB(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "solveB: %v\n", err)
		os.Exit(2)
	}
	fmt.Printf("solveB: %d\n", partB)
}
