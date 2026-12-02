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
	res_1, err := solveA(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "solveA: %v\n", err)
		os.Exit(2)
	}
	fmt.Fprintf(os.Stdout, "solveA: %d\n", res_1)
}
