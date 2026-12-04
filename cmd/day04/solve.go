package main

import "strings"

type Color int

const (
	unknown Color = iota // first makes it 0, which is the default on lookup
	red
	orange
	yellow
	green
	blue
	violet
)

var colors = map[Color]rune{
	unknown: '?',
	red:     'r',
	orange:  'o',
	yellow:  'y',
	green:   'g',
	blue:    'b',
	violet:  'v',
}

var colorsByRune = reverseColors(colors)

func reverseColors(colors map[Color]rune) map[rune]Color {
	reversed := make(map[rune]Color, len(colors))
	for color, r := range colors {
		reversed[r] = color
	}
	return reversed
}

func solveLine(line string) (int, error) {
	sequence := []Color{}
	for _, r := range line {
		sequence = append(sequence, colorsByRune[r])
	}
	return shortestPeriod(sequence), nil
}

func shortestPeriod(sequence []Color) int {
	for period := 1; period <= len(sequence); period++ {
		slots := make(map[int]Color)
		fits := true

		for i, color := range sequence {
			if color == unknown {
				continue
			}

			slot := i % period
			if previous, ok := slots[slot]; ok && previous != color {
				fits = false
				break
			}
			slots[slot] = color
		}

		if fits {
			return period
		}
	}
	return 1
}

func solve(input string) (int, int, error) {
	sum := 0
	for line := range strings.Lines(strings.TrimSpace(input)) {
		val, err := solveLine(strings.TrimSpace(line))
		if err != nil {
			return 0, 0, err
		}
		sum += val
	}
	noNewLines := strings.ReplaceAll(strings.TrimSpace(input), "\n", "")
	longest, _ := solveLine(noNewLines)
	return sum, longest, nil
}
