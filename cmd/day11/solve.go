package main

import (
	"fmt"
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

func (c Cmd) String() string {
	return fmt.Sprintf("Cmd{Add: %v, Value: %d, If: %T}", c.Add, c.Value, c.If)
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

func solve(input string) (int, int, error) {
	input = strings.TrimSpace(input)
	cmds := []Cmd{}
	for line := range strings.Lines(input) {
		cmd := parseSingle(strings.TrimSpace(line))
		cmds = append(cmds, cmd)
	}
	acc := 2026
	for _, cmd := range cmds {
		acc = cmd.Apply(acc)
	}
	return acc, 0, nil
}
