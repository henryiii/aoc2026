package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const target = 2026

// interval is an inclusive range of integers.
type interval struct {
	first, last int
}

func (i interval) contains(n int) bool {
	return i.first <= n && n <= i.last
}

// command is "acc = acc + value" or, if negate is set, "acc = value - acc".
// It only changes acc values inside when.
type command struct {
	negate bool
	value  int
	when   interval
}

func (c command) apply(acc int) int {
	switch {
	case !c.when.contains(acc):
		return acc
	case c.negate:
		return c.value - acc
	default:
		return acc + c.value
	}
}

// reverse returns the inputs that produce the given outputs. Both are sorted
// and disjoint.
func (c command) reverse(outputs []interval) []interval {
	var inputs []interval
	for _, out := range outputs {
		// Values outside when pass through unchanged.
		if out.first < c.when.first {
			inputs = append(inputs, interval{out.first, min(out.last, c.when.first-1)})
		}
		if out.last > c.when.last {
			inputs = append(inputs, interval{max(out.first, c.when.last+1), out.last})
		}

		in := interval{out.first - c.value, out.last - c.value}
		if c.negate {
			in = interval{c.value - out.last, c.value - out.first}
		}
		in = interval{max(in.first, c.when.first), min(in.last, c.when.last)}
		if in.first <= in.last {
			inputs = append(inputs, in)
		}
	}

	slices.SortFunc(inputs, func(a, b interval) int {
		return cmp.Compare(a.first, b.first)
	})
	// Join adjacent intervals, or the count can double with each command.
	merged := inputs[:0]
	for _, in := range inputs {
		if n := len(merged); n > 0 && merged[n-1].last+1 == in.first {
			merged[n-1].last = in.last
		} else {
			merged = append(merged, in)
		}
	}
	return merged
}

// parseLine reads "acc = acc + N" or "acc = N - acc", with an optional
// "if acc < M" or "if acc > M" suffix.
func parseLine(line string) (command, error) {
	fields := strings.Fields(line)
	if len(fields) != 5 && len(fields) != 9 {
		return command{}, fmt.Errorf("malformed command %q", line)
	}

	cmd := command{when: interval{math.MinInt, math.MaxInt}}
	number := fields[4]
	if fields[3] == "-" {
		cmd.negate = true
		number = fields[2]
	}
	var err error
	if cmd.value, err = strconv.Atoi(number); err != nil {
		return command{}, fmt.Errorf("command %q: %w", line, err)
	}

	if len(fields) == 9 {
		limit, err := strconv.Atoi(fields[8])
		if err != nil {
			return command{}, fmt.Errorf("command %q: %w", line, err)
		}
		switch fields[7] {
		case "<":
			cmd.when.last = limit - 1
		case ">":
			cmd.when.first = limit + 1
		default:
			return command{}, fmt.Errorf("command %q: unknown comparison %q", line, fields[7])
		}
	}
	return cmd, nil
}

func parse(input string) ([]command, error) {
	var cmds []command
	for line := range strings.Lines(strings.TrimSpace(input)) {
		cmd, err := parseLine(line)
		if err != nil {
			return nil, err
		}
		cmds = append(cmds, cmd)
	}
	return cmds, nil
}

func solve(input string) (int, int, error) {
	cmds, err := parse(input)
	if err != nil {
		return 0, 0, err
	}

	acc := target
	for _, cmd := range cmds {
		acc = cmd.apply(acc)
	}

	starts := []interval{{target, target}}
	for _, cmd := range slices.Backward(cmds) {
		starts = cmd.reverse(starts)
	}
	count := 0
	for _, s := range starts {
		count += s.last - s.first + 1
	}
	return acc, count, nil
}
