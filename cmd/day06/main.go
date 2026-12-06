package main

import "github.com/henryiii/aoc2026/internal/aoc"

func main() {
	aoc.Run(func(input string) (int, string, error) {
		return solve(input, 2026, [3]aoc.Point{
			{Row: 47, Col: 30},
			{Row: 29, Col: 59},
			{Row: 56, Col: 35},
		})
	})
}
