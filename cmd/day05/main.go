package main

import (
	"flag"
	"log/slog"

	"github.com/henryiii/aoc2026/internal/aoc"
)

func main() {
	debug := flag.Bool("debug", false, "log values reached in up to three button presses")
	flag.Parse()
	if *debug {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}
	aoc.Run(solve)
}
