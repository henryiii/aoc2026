package main

import (
	"fmt"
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

func (c Cmd) Reverse(reverse *map[int]bool) {
	newReverse := map[int]bool{}
	for acc := range *reverse {
		var stdVal int
		if c.Add {
			stdVal = acc - c.Value
		} else {
			stdVal = c.Value - acc
		}
		if !c.If.Condition(acc) {
			newReverse[acc] = true
		}
		if c.If.Condition(stdVal) {
			newReverse[stdVal] = true
		}
	}
	*reverse = newReverse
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

	reverse := map[int]bool{2026: true}
	for i, cmd := range slices.Backward(cmds) {
		fmt.Printf("(%d/%d) Reversing with initial map: %v", i+1, len(cmds), len(reverse))
		cmd.Reverse(&reverse)
		fmt.Printf(" -> %v\n", len(reverse))
	}
	fmt.Printf("%v\n", reverse)
	return acc, len(reverse), nil
}
