package aoc

import (
	"fmt"
	"io"
	"os"
)

// Run reads the puzzle input and prints each answer as it is solved.
func Run[T int | string, U int | string](solve func(string) (T, U, error)) {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input: %v\n", err)
		os.Exit(1)
	}
	partA, partB, err := solve(string(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "solve: %v\n", err)
		os.Exit(2)
	}
	fmt.Printf("solveA: %v\n", partA)
	fmt.Printf("solveB: %v\n", partB)
}
