package main

import "strings"

func shortestPeriod(sequence string) int {
	for period := 1; period <= len(sequence); period++ {
		slots := make([]byte, period)
		fits := true

		for i := range len(sequence) {
			color := sequence[i]
			if color == '?' {
				continue
			}

			slot := i % period
			if previous := slots[slot]; previous != 0 && previous != color {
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
	var combined strings.Builder
	for line := range strings.Lines(strings.TrimSpace(input)) {
		line = strings.TrimSpace(line)
		sum += shortestPeriod(line)
		combined.WriteString(line)
	}
	return sum, shortestPeriod(combined.String()), nil
}
