package main

import "math/big"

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
