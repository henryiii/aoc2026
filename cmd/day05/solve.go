package main

import (
	"regexp"
	"strconv"
	"strings"
)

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
	inf_sum := computeInfSum(buttons)

	return sum, inf_sum, nil
}

func computeSum3(buttons []Op) int {
	values := map[int]bool{}

	for button1 := range buttons {
		for button2 := range buttons {
			for button3 := range buttons {
				result := 0
				result = buttons[button1].Compute(result)
				values[result] = true
				result = buttons[button2].Compute(result)
				values[result] = true
				result = buttons[button3].Compute(result)
				values[result] = true
			}
		}
	}

	// Debug printout of all seen values
	// keys := slices.Collect(maps.Keys(values))
	// slices.Sort(keys)
	// for _, value := range keys {
	// 	println(value)
	// }

	sum := 0
	for value := range values {
		sum += value
	}
	return sum
}

func computeInfSum(buttons []Op) int {
	values := map[int]bool{}
	return computeRecursiveSum(buttons, values, 0)
}

func computeRecursiveSum(buttons []Op, values map[int]bool, value int) int {
	if value > 9999 || values[value] {
		return 0
	}
	values[value] = true

	sum := value
	for _, button := range buttons {
		sum += computeRecursiveSum(buttons, values, button.Compute(value))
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
