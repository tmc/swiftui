//go:build darwin && arm64

package main

import (
	"fmt"
	"math"
	"strconv"
)

type calc struct {
	display interface {
		Get() string
		Set(string)
	}
	firstOp   float64
	pendingOp string
	newDigit  bool
}

func (c *calc) inputDigit(d string) {
	cur := c.display.Get()
	if c.newDigit || cur == "0" {
		c.display.Set(d)
		c.newDigit = false
	} else {
		c.display.Set(cur + d)
	}
}

func (c *calc) inputDot() {
	cur := c.display.Get()
	if c.newDigit {
		c.display.Set("0.")
		c.newDigit = false
		return
	}
	for _, ch := range cur {
		if ch == '.' {
			return
		}
	}
	c.display.Set(cur + ".")
}

func (c *calc) inputOp(op string) {
	c.evaluate()
	c.firstOp = c.displayVal()
	c.pendingOp = op
	c.newDigit = true
}

func (c *calc) evaluate() {
	if c.pendingOp == "" {
		return
	}
	second := c.displayVal()
	var result float64
	switch c.pendingOp {
	case "+":
		result = c.firstOp + second
	case "-":
		result = c.firstOp - second
	case "×":
		result = c.firstOp * second
	case "÷":
		if second == 0 {
			c.display.Set("Error")
			c.pendingOp = ""
			c.newDigit = true
			return
		}
		result = c.firstOp / second
	}
	c.pendingOp = ""
	c.display.Set(formatNumber(result))
	c.newDigit = true
}

func (c *calc) clear() {
	c.display.Set("0")
	c.firstOp = 0
	c.pendingOp = ""
	c.newDigit = false
}

func (c *calc) toggleSign() {
	v := c.displayVal()
	c.display.Set(formatNumber(-v))
}

func (c *calc) percent() {
	v := c.displayVal()
	c.display.Set(formatNumber(v / 100))
}

func (c *calc) displayVal() float64 {
	v, err := strconv.ParseFloat(c.display.Get(), 64)
	if err != nil {
		return 0
	}
	return v
}

func formatNumber(v float64) string {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return "Error"
	}
	if v == math.Trunc(v) && math.Abs(v) < 1e15 {
		return fmt.Sprintf("%g", v)
	}
	return strconv.FormatFloat(v, 'g', 10, 64)
}
