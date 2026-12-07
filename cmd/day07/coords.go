package main

import "math/big"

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
