package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type If interface {
	Condition(int) bool
}

type None struct{}

type Greater struct {
	Amount int
}

type Less struct {
	Amount int
}

func (g Greater) Condition(acc int) bool {
	return acc > g.Amount
}

func (l Less) Condition(acc int) bool {
	return acc < l.Amount
}

func (None) Condition(int) bool {
	return true
}

type Cmd struct {
	Add   bool
	Value int
	If    If
}

func (c Cmd) Apply(acc int) int {
	if c.If.Condition(acc) {
		if c.Add {
			return acc + c.Value
		} else {
			return c.Value - acc
		}
	}
	return acc
}

type interval struct {
	first int
	last  int
}

func appendIntersection(intervals []interval, a, b interval) []interval {
	first, last := max(a.first, b.first), min(a.last, b.last)
	if first <= last {
		return append(intervals, interval{first, last})
	}
	return intervals
}

func (c Cmd) Reverse(outputs []interval) []interval {
	applied := interval{math.MinInt, math.MaxInt}
	skipped := interval{1, 0}
	switch condition := c.If.(type) {
	case Less:
		skipped = interval{condition.Amount, math.MaxInt}
		applied = interval{1, 0}
		if condition.Amount > math.MinInt {
			applied = interval{math.MinInt, condition.Amount - 1}
		}
	case Greater:
		skipped = interval{math.MinInt, condition.Amount}
		applied = interval{1, 0}
		if condition.Amount < math.MaxInt {
			applied = interval{condition.Amount + 1, math.MaxInt}
		}
	}

	inputs := make([]interval, 0, len(outputs))
	for _, output := range outputs {
		inputs = appendIntersection(inputs, output, skipped)
		var first, last int
		if c.Add {
			first, last = output.first-c.Value, output.last-c.Value
		} else {
			first, last = c.Value-output.last, c.Value-output.first
		}
		if first <= last {
			inputs = appendIntersection(inputs, interval{first, last}, applied)
		} else {
			// The inverse wraps across the integer limits.
			inputs = appendIntersection(inputs, interval{math.MinInt, last}, applied)
			inputs = appendIntersection(inputs, interval{first, math.MaxInt}, applied)
		}
	}

	slices.SortFunc(inputs, func(a, b interval) int {
		return cmp.Compare(a.first, b.first)
	})
	merged := inputs[:0]
	for _, current := range inputs {
		if len(merged) > 0 {
			last := &merged[len(merged)-1]
			if current.first <= last.last || current.first == last.last+1 {
				last.last = max(last.last, current.last)
				continue
			}
		}
		merged = append(merged, current)
	}
	return merged
}

func parseSingle(input string) Cmd {
	parts := strings.Split(input, " ")
	add := parts[3] == "+"
	var value int
	if add {
		value, _ = strconv.Atoi(parts[4])
	} else {
		value, _ = strconv.Atoi(parts[2])
	}
	if len(parts) > 5 {
		if parts[7] == "<" {
			amount, _ := strconv.Atoi(parts[8])
			return Cmd{Add: add, Value: value, If: Less{Amount: amount}}
		} else {
			amount, _ := strconv.Atoi(parts[8])
			return Cmd{Add: add, Value: value, If: Greater{Amount: amount}}
		}
	}
	return Cmd{Add: add, Value: value, If: None{}}
}

func parse(input string) []Cmd {
	input = strings.TrimSpace(input)
	cmds := []Cmd{}
	for line := range strings.Lines(input) {
		cmd := parseSingle(strings.TrimSpace(line))
		cmds = append(cmds, cmd)
	}
	return cmds
}

func solve(input string) (int, int, error) {
	acc := 2026
	cmds := parse(input)
	for _, cmd := range cmds {
		acc = cmd.Apply(acc)
	}

	reverse := []interval{{2026, 2026}}
	for _, cmd := range slices.Backward(cmds) {
		reverse = cmd.Reverse(reverse)
	}
	count := 0
	for _, r := range reverse {
		width := uint(r.last) - uint(r.first)
		if width >= uint(math.MaxInt-count) {
			return acc, 0, fmt.Errorf("part two count exceeds int range")
		}
		count += int(width) + 1
	}
	return acc, count, nil
}
