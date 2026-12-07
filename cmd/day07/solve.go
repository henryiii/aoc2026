// Original part 1 by me only, but the direction I took was wrong for part 2. I
// used codex to rework into a system of linear equations so part 2 could be
// solved.

package main

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

var (
	fixedRule    = regexp.MustCompile(`^(\w+) is at (\d+),(\d+)$`)
	relativeRule = regexp.MustCompile(`^(\w+) is ([+\-]\d+),([+\-]\d+) from (\w+)$`)
	middleRule   = regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)
)

type coordinates [2]big.Rat

func (c *coordinates) Set(x, y string) {
	c[0].SetString(x)
	c[1].SetString(y)
}

func (c *coordinates) SubScaled(other *coordinates, factor *big.Rat) {
	var term big.Rat
	for axis := range c {
		term.Mul(&other[axis], factor)
		c[axis].Sub(&c[axis], &term)
	}
}

func (c *coordinates) Quo(factor *big.Rat) {
	for axis := range c {
		c[axis].Quo(&c[axis], factor)
	}
}

func (c *coordinates) Neg() {
	for axis := range c {
		c[axis].Neg(&c[axis])
	}
}

func (c *coordinates) IsZero() bool {
	return c[0].Sign() == 0 && c[1].Sign() == 0
}

func (c *coordinates) String() string {
	return c[0].RatString() + "," + c[1].RatString()
}

// An equation uses the same coefficients for the x and y coordinates.
type equation struct {
	coefficients map[string]*big.Rat
	value        coordinates
}

func coordinateEquation(name string) *equation {
	return &equation{coefficients: map[string]*big.Rat{name: big.NewRat(1, 1)}}
}

func (eq *equation) addCoefficient(name string, value *big.Rat) {
	coefficient := eq.coefficients[name]
	if coefficient == nil {
		coefficient = new(big.Rat)
	}
	coefficient.Add(coefficient, value)
	if coefficient.Sign() == 0 {
		delete(eq.coefficients, name)
	} else {
		eq.coefficients[name] = coefficient
	}
}

type system map[string]*equation

// Each row stores pivot + Σ(coefficient × landmark) = value.
// The remaining landmark names sort after the pivot.
func (rows system) reduce(eq *equation) string {
	for len(eq.coefficients) > 0 {
		var name string
		for candidate := range eq.coefficients {
			if name == "" || candidate < name {
				name = candidate
			}
		}

		row, ok := rows[name]
		if !ok {
			return name
		}

		factor := eq.coefficients[name]
		delete(eq.coefficients, name)
		var term big.Rat
		for reference, coefficient := range row.coefficients {
			term.Mul(coefficient, factor)
			eq.addCoefficient(reference, term.Neg(&term))
		}
		eq.value.SubScaled(&row.value, factor)
	}
	return ""
}

func (rows system) add(eq *equation) bool {
	name := rows.reduce(eq)
	if name == "" {
		return eq.value.IsZero()
	}

	factor := eq.coefficients[name]
	delete(eq.coefficients, name)
	for _, coefficient := range eq.coefficients {
		coefficient.Quo(coefficient, factor)
	}
	eq.value.Quo(factor)
	rows[name] = eq
	return true
}

func (rows system) position(name string) (string, error) {
	// Reducing name = 0 leaves 0 = -position if the position is unique.
	eq := coordinateEquation(name)
	if rows.reduce(eq) != "" {
		return "", fmt.Errorf("position of %s is underdetermined", name)
	}
	eq.value.Neg()
	return eq.value.String(), nil
}

func parseRule(line string) *equation {
	if matches := fixedRule.FindStringSubmatch(line); matches != nil {
		eq := coordinateEquation(matches[1])
		eq.value.Set(matches[2], matches[3])
		return eq
	}
	if matches := relativeRule.FindStringSubmatch(line); matches != nil {
		eq := coordinateEquation(matches[1])
		eq.addCoefficient(matches[4], big.NewRat(-1, 1))
		eq.value.Set(matches[2], matches[3])
		return eq
	}
	if matches := middleRule.FindStringSubmatch(line); matches != nil {
		eq := coordinateEquation(matches[1])
		eq.addCoefficient(matches[1], big.NewRat(1, 1))
		eq.addCoefficient(matches[2], big.NewRat(-1, 1))
		eq.addCoefficient(matches[3], big.NewRat(-1, 1))
		return eq
	}
	return nil
}

func parse(input string) (system, error) {
	rows := make(system)
	lineNumber := 0
	for line := range strings.Lines(input) {
		lineNumber++
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		eq := parseRule(line)
		if eq == nil {
			return nil, fmt.Errorf("line %d: invalid rule: %q", lineNumber, line)
		}
		if !rows.add(eq) {
			return nil, fmt.Errorf("line %d: inconsistent rule: %q", lineNumber, line)
		}
	}
	return rows, nil
}

func solve(input string) (string, string, error) {
	rows, err := parse(input)
	if err != nil {
		return "", "", err
	}
	shovel, err := rows.position("SHOVEL")
	if err != nil {
		return "", "", err
	}
	target, err := rows.position("X")
	return shovel, target, err
}
