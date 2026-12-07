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

// An equation uses the same coefficients for the x and y coordinates.
type equation struct {
	coefficients map[string]*big.Rat
	value        [2]big.Rat
}

func coordinateEquation(name string) equation {
	return equation{coefficients: map[string]*big.Rat{name: big.NewRat(1, 1)}}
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

type system map[string]equation

// Each pivot row expresses its landmark in terms of names that sort after it.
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
		for axis := range eq.value {
			term.Mul(&row.value[axis], factor)
			eq.value[axis].Sub(&eq.value[axis], &term)
		}
	}
	return ""
}

func (rows system) add(eq equation) bool {
	name := rows.reduce(&eq)
	if name == "" {
		return eq.value[0].Sign() == 0 && eq.value[1].Sign() == 0
	}

	factor := eq.coefficients[name]
	delete(eq.coefficients, name)
	for _, coefficient := range eq.coefficients {
		coefficient.Quo(coefficient, factor)
	}
	for axis := range eq.value {
		eq.value[axis].Quo(&eq.value[axis], factor)
	}
	rows[name] = eq
	return true
}

func (rows system) position(name string) (string, error) {
	// Reducing name = 0 leaves 0 = -position if the position is unique.
	eq := coordinateEquation(name)
	if rows.reduce(&eq) != "" {
		return "", fmt.Errorf("position of %s is underdetermined", name)
	}
	return eq.value[0].Neg(&eq.value[0]).RatString() + "," +
		eq.value[1].Neg(&eq.value[1]).RatString(), nil
}

func parse(input string) (system, error) {
	rows := make(system)
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		var eq equation
		switch {
		case strings.Contains(line, " is at "):
			matches := fixedRule.FindStringSubmatch(line)
			if matches == nil {
				return nil, fmt.Errorf("invalid fixed position: %q", line)
			}
			eq = coordinateEquation(matches[1])
			eq.value[0].SetString(matches[2])
			eq.value[1].SetString(matches[3])
		case strings.Contains(line, " is between "):
			matches := middleRule.FindStringSubmatch(line)
			if matches == nil {
				return nil, fmt.Errorf("invalid midpoint: %q", line)
			}
			eq = coordinateEquation(matches[1])
			eq.addCoefficient(matches[1], big.NewRat(1, 1))
			eq.addCoefficient(matches[2], big.NewRat(-1, 1))
			eq.addCoefficient(matches[3], big.NewRat(-1, 1))
		default:
			matches := relativeRule.FindStringSubmatch(line)
			if matches == nil {
				return nil, fmt.Errorf("invalid relative position: %q", line)
			}
			eq = coordinateEquation(matches[1])
			eq.addCoefficient(matches[4], big.NewRat(-1, 1))
			eq.value[0].SetString(matches[2])
			eq.value[1].SetString(matches[3])
		}
		if !rows.add(eq) {
			return nil, fmt.Errorf("inconsistent rule: %q", line)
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
