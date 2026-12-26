package main

import "testing"

func TestCalculate(t *testing.T) {
	for expr, want := range map[string]string{
		"2 + 3": "OK 5", "2 - 3": "OK -1", "-6 * 7": "OK -42", "7 / 2": "OK 3.5",
		"1 / -0": "ERR division by zero", "2 ^ 3": "ERR operator", "1 +": "ERR syntax",
		"x + 1": "ERR number", "Inf - 2": "ERR number", "1 + NaN": "ERR number", "1e308 * 10": "ERR overflow",
	} {
		if got := calculate(expr); got != want {
			t.Errorf("%q: got %q, want %q", expr, got, want)
		}
	}
}
