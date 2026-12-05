package main

import (
	"context"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// We are using a variant-like structure here.
// Based on https://kevinmorio.com/posts/2023/02/26/variant-types-in-go-with-type-constraints.html
// Another option would be to store a list of functors.

type Append int                 // [A]
type Multiply int               // [*A]
type Divide int                 // [/A]
type Replace struct{ A, B int } // [A->B]
type Oct struct{}               // [oct]
type Backspace struct{}         // [bksp]

type Op interface {
	Compute(int) int
}

func (op Append) Compute(input int) int {
	return input*10 + int(op)
}
func (op Multiply) Compute(input int) int {
	return input * int(op)
}
func (op Divide) Compute(input int) int {
	return input / int(op)
}
func (op Replace) Compute(input int) int {
	result := 0
	place := 1
	for input > 0 || place == 1 {
		digit := input % 10
		if digit == op.A {
			digit = op.B
		}
		result += digit * place
		input /= 10
		place *= 10
	}
	return result
}
func (Oct) Compute(input int) int {
	result := 0
	place := 1
	for input > 0 {
		result += (input % 8) * place
		input /= 8
		place *= 10
	}
	return result
}
func (Backspace) Compute(input int) int {
	return input / 10
}

func solve(input string) (int, int, error) {
	buttons := []Op{}
	for _, token := range strings.Split(strings.TrimSpace(input), " ") {
		if op := tokenToOp(token); op != nil {
			buttons = append(buttons, op)
		}
	}

	sum := computeSum3(buttons)
	infSum := computeInfSum(buttons)

	return sum, infSum, nil
}

func computeSum3(buttons []Op) int {
	seen := map[int]bool{}

	for _, first := range buttons {
		afterFirst := first.Compute(0)
		seen[afterFirst] = true
		for _, second := range buttons {
			afterSecond := second.Compute(afterFirst)
			seen[afterSecond] = true
			for _, third := range buttons {
				seen[third.Compute(afterSecond)] = true
			}
		}
	}

	if slog.Default().Enabled(context.Background(), slog.LevelDebug) {
		for _, value := range slices.Sorted(maps.Keys(seen)) {
			slog.Debug("Reached value", "value", value)
		}
	}

	sum := 0
	for value := range seen {
		sum += value
	}
	return sum
}

func computeInfSum(buttons []Op) int {
	seen := map[int]bool{}
	return computeRecursiveSum(buttons, seen, 0)
}

func computeRecursiveSum(buttons []Op, seen map[int]bool, value int) int {
	const maxDisplay = 9999
	if value > maxDisplay || seen[value] {
		return 0
	}
	seen[value] = true

	sum := value
	for _, button := range buttons {
		sum += computeRecursiveSum(buttons, seen, button.Compute(value))
	}
	return sum
}

func tokenToOp(token string) Op {
	switch {
	case regexp.MustCompile(`^\[\d+\]$`).MatchString(token):
		re := regexp.MustCompile(`\d+`)
		num := re.FindString(token)
		return Append(toInt(num))
	case regexp.MustCompile(`^\[\*\d+\]$`).MatchString(token):
		re := regexp.MustCompile(`\d+`)
		num := re.FindString(token)
		return Multiply(toInt(num))
	case regexp.MustCompile(`^\[/\d+\]$`).MatchString(token):
		re := regexp.MustCompile(`\d+`)
		num := re.FindString(token)
		return Divide(toInt(num))
	case regexp.MustCompile(`^\[\d+->\d+\]$`).MatchString(token):
		re := regexp.MustCompile(`\d+`)
		nums := re.FindAllString(token, -1)
		return Replace{A: toInt(nums[0]), B: toInt(nums[1])}
	case token == "[oct]":
		return Oct{}
	case token == "[bksp]":
		return Backspace{}
	}
	return nil
}

func toInt(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}
