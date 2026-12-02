package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read input: %v\n", err)
		os.Exit(1)
	}
	res_a, err := solveA(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "solveA: %v\n", err)
		os.Exit(2)
	}
	fmt.Fprintf(os.Stdout, "solveA: %d\n", res_a)
	res_b, err := solveB(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "solveB: %v\n", err)
		os.Exit(2)
	}
	fmt.Fprintf(os.Stdout, "solveB: %d\n", res_b)
}
