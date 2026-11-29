//go:build darwin && arm64

package main

import "testing"

type displayValue string

func (d *displayValue) Get() string  { return string(*d) }
func (d *displayValue) Set(s string) { *d = displayValue(s) }

func TestCalculator(t *testing.T) {
	for _, test := range []struct {
		keys []string
		want string
	}{
		{[]string{"1", "2", ".", "5", "+", "7", ".", "5", "="}, "20"},
		{[]string{"9", "×", "3", "-", "2", "="}, "25"},
		{[]string{"8", "÷", "0", "="}, "Error"},
		{[]string{"8", "÷", "0", "=", "4"}, "4"},
		{[]string{"5", "±", "%"}, "-0.05"},
		{[]string{"1", ".", ".", "2"}, "1.2"},
		{[]string{"5", "+", "C", "2", "="}, "2"},
	} {
		display := displayValue("0")
		c := calc{display: &display}
		for _, key := range test.keys {
			switch key {
			case "+", "-", "×", "÷":
				c.inputOp(key)
			case "=":
				c.evaluate()
			case ".":
				c.inputDot()
			case "±":
				c.toggleSign()
			case "%":
				c.percent()
			case "C":
				c.clear()
			default:
				c.inputDigit(key)
			}
		}
		if got := display.Get(); got != test.want {
			t.Errorf("%v = %q, want %q", test.keys, got, test.want)
		}
	}
}
